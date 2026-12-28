package quality

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"sort"
	"strings"
)

// RangeSet is a sorted, merged set of IPv4 ranges for fast lookups.
type RangeSet struct {
	ranges [][2]uint32
}

// Len is the number of merged ranges.
func (r *RangeSet) Len() int {
	if r == nil {
		return 0
	}
	return len(r.ranges)
}

// ParseRanges reads one CIDR or address per line; blank lines, comments
// and IPv6 entries are skipped.
func ParseRanges(reader io.Reader) (*RangeSet, error) {
	set := &RangeSet{}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if index := strings.IndexAny(line, "#;"); index >= 0 {
			line = strings.TrimSpace(line[:index])
		}
		if line == "" {
			continue
		}
		var prefix netip.Prefix
		if strings.Contains(line, "/") {
			parsed, err := netip.ParsePrefix(line)
			if err != nil {
				continue
			}
			prefix = parsed.Masked()
		} else {
			addr, err := netip.ParseAddr(line)
			if err != nil {
				continue
			}
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		if !prefix.Addr().Is4() {
			continue
		}
		start := ipv4Uint(prefix.Addr())
		size := uint64(1) << (32 - prefix.Bits())
		set.ranges = append(set.ranges, [2]uint32{start, uint32(uint64(start) + size - 1)})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	set.merge()
	return set, nil
}

func (r *RangeSet) merge() {
	sort.Slice(r.ranges, func(i, j int) bool { return r.ranges[i][0] < r.ranges[j][0] })
	merged := r.ranges[:0]
	for _, item := range r.ranges {
		if n := len(merged); n > 0 && uint64(item[0]) <= uint64(merged[n-1][1])+1 {
			if item[1] > merged[n-1][1] {
				merged[n-1][1] = item[1]
			}
			continue
		}
		merged = append(merged, item)
	}
	r.ranges = merged
}

// Contains reports whether the IPv4 address is in the set.
func (r *RangeSet) Contains(ip string) bool {
	if r == nil || len(r.ranges) == 0 {
		return false
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	if !addr.Is4() {
		return false
	}
	value := ipv4Uint(addr)
	index := sort.Search(len(r.ranges), func(i int) bool { return r.ranges[i][1] >= value })
	return index < len(r.ranges) && r.ranges[index][0] <= value
}

func ipv4Uint(addr netip.Addr) uint32 {
	b := addr.As4()
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

// FetchRanges downloads and merges every list. It fails when any list
// cannot be read, so a partial list never silently weakens the checks.
func FetchRanges(ctx context.Context, client *http.Client, urls []string) (*RangeSet, error) {
	if client == nil {
		client = http.DefaultClient
	}
	all := &RangeSet{}
	for _, url := range urls {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		response, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			return nil, fmt.Errorf("%s: HTTP %d", url, response.StatusCode)
		}
		set, err := ParseRanges(io.LimitReader(response.Body, 32<<20))
		response.Body.Close()
		if err != nil {
			return nil, err
		}
		all.ranges = append(all.ranges, set.ranges...)
	}
	all.merge()
	if len(all.ranges) == 0 {
		return nil, fmt.Errorf("no ranges")
	}
	return all, nil
}

// IPLists holds the datacenter and VPN range sets of one run.
type IPLists struct {
	Datacenter *RangeSet
	VPN        *RangeSet
}

// Loaded reports whether both lists are available.
func (l *IPLists) Loaded() bool {
	return l != nil && l.Datacenter.Len() > 0 && l.VPN.Len() > 0
}

// Annotate marks every cached IP that is in a list. The marks are not
// saved: they are recomputed from fresh lists each run.
func (l *IPLists) Annotate(intel *IntelStore) (datacenter, vpn int) {
	if l == nil {
		return 0, 0
	}
	for ip, info := range intel.Data.IPs {
		if info == nil {
			continue
		}
		info.InDatacenterList = l.Datacenter.Contains(ip)
		info.InVPNList = l.VPN.Contains(ip)
		if info.InDatacenterList {
			datacenter++
		}
		if info.InVPNList {
			vpn++
		}
	}
	return datacenter, vpn
}
