// Package cdnscan finds fast Cloudflare edge IPs ("clean IPs"): it samples
// addresses from Cloudflare's published IPv4 ranges and measures a TCP + TLS
// handshake to each with a Cloudflare-fronted SNI. Every stage is bounded
// (sample size, concurrency, per-IP timeout and an overall deadline).
//
// The scan runs on GitHub's servers outside Iran: the IPs that are fast and
// reachable from an Iranian ISP can differ, so the results are a starting
// point, not a guarantee.
package cdnscan

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// FallbackRanges is Cloudflare's IPv4 list (https://www.cloudflare.com/ips-v4)
// used when the live list cannot be fetched.
var FallbackRanges = []string{
	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
	"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
	"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
	"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
}

// ParseRanges reads one IPv4 CIDR per line, ignoring blanks, comments and
// anything that is not an IPv4 prefix.
func ParseRanges(text string) []netip.Prefix {
	var out []netip.Prefix
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		prefix, err := netip.ParsePrefix(line)
		if err != nil || !prefix.Addr().Is4() || prefix.Bits() < 8 {
			continue
		}
		out = append(out, prefix.Masked())
	}
	return out
}

// Fallback returns FallbackRanges parsed.
func Fallback() []netip.Prefix { return ParseRanges(strings.Join(FallbackRanges, "\n")) }

// FetchRanges downloads the range list; on any failure it returns the
// built-in list and the error that caused the fallback.
func FetchRanges(ctx context.Context, client *http.Client, rawURL string) ([]netip.Prefix, error) {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return Fallback(), err
	}
	response, err := client.Do(request)
	if err != nil {
		return Fallback(), err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Fallback(), fmt.Errorf("ranges: HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return Fallback(), err
	}
	prefixes := ParseRanges(string(body))
	if len(prefixes) == 0 {
		return Fallback(), fmt.Errorf("ranges: no IPv4 prefixes in the response")
	}
	return prefixes, nil
}

// Contains reports whether ip is inside one of the prefixes.
func Contains(prefixes []netip.Prefix, ip string) bool {
	addr, err := netip.ParseAddr(strings.Trim(ip, "[]"))
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// Sample picks up to n distinct addresses, spread over the prefixes in
// proportion to their size and skipping network/broadcast style .0/.255.
func Sample(prefixes []netip.Prefix, n int, rng *rand.Rand) []netip.Addr {
	if n <= 0 || len(prefixes) == 0 {
		return nil
	}
	sizes := make([]uint64, len(prefixes))
	var total uint64
	for index, prefix := range prefixes {
		sizes[index] = 1 << uint(32-prefix.Bits())
		total += sizes[index]
	}
	if uint64(n) > total/2 {
		n = int(total / 2)
	}
	seen := make(map[netip.Addr]bool, n)
	out := make([]netip.Addr, 0, n)
	for attempts := 0; len(out) < n && attempts < n*20; attempts++ {
		pick := uint64(rng.Int63n(int64(total)))
		index := 0
		for pick >= sizes[index] {
			pick -= sizes[index]
			index++
		}
		base := prefixes[index].Addr().As4()
		value := binary.BigEndian.Uint32(base[:]) + uint32(pick)
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], value)
		if raw[3] == 0 || raw[3] == 255 {
			continue
		}
		addr := netip.AddrFrom4(raw)
		if !seen[addr] {
			seen[addr] = true
			out = append(out, addr)
		}
	}
	return out
}

// Result is one IP that completed the handshake.
type Result struct {
	IP      string `json:"ip"`
	Latency int    `json:"latency_ms"`
}

// Scanner measures TCP + TLS handshakes.
type Scanner struct {
	SNI         string
	Port        int
	Concurrency int
	Timeout     time.Duration
	// Dial is replaced in tests; it defaults to a plain TCP dialer.
	Dial func(ctx context.Context, network, address string) (net.Conn, error)
	// TLSConfig is replaced in tests; it defaults to normal certificate
	// verification for SNI, which proves the edge really serves that host.
	TLSConfig *tls.Config
}

// Scan handshakes with every IP until ctx ends and returns the successful
// ones, fastest first.
func (s *Scanner) Scan(ctx context.Context, ips []netip.Addr) []Result {
	workers := s.Concurrency
	if workers <= 0 {
		workers = 32
	}
	dial := s.Dial
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	port := s.Port
	if port <= 0 {
		port = 443
	}
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = 1500 * time.Millisecond
	}
	jobs := make(chan netip.Addr)
	var mu sync.Mutex
	var results []Result
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range jobs {
				if latency, ok := s.handshake(ctx, dial, ip, port, timeout); ok {
					mu.Lock()
					results = append(results, Result{IP: ip.String(), Latency: latency})
					mu.Unlock()
				}
			}
		}()
	}
feed:
	for _, ip := range ips {
		if ctx.Err() != nil {
			break
		}
		select {
		case jobs <- ip:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	wg.Wait()
	sort.Slice(results, func(i, j int) bool {
		if results[i].Latency != results[j].Latency {
			return results[i].Latency < results[j].Latency
		}
		return results[i].IP < results[j].IP
	})
	return results
}

func (s *Scanner) handshake(ctx context.Context, dial func(context.Context, string, string) (net.Conn, error), ip netip.Addr, port int, timeout time.Duration) (int, bool) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	started := time.Now()
	conn, err := dial(ctx, "tcp", net.JoinHostPort(ip.String(), strconv.Itoa(port)))
	if err != nil {
		return 0, false
	}
	defer conn.Close()
	config := s.TLSConfig
	if config == nil {
		config = &tls.Config{ServerName: s.SNI, MinVersion: tls.VersionTLS12}
	} else {
		config = config.Clone()
		if config.ServerName == "" {
			config.ServerName = s.SNI
		}
	}
	client := tls.Client(conn, config)
	if err := client.HandshakeContext(ctx); err != nil {
		return 0, false
	}
	millis := int(time.Since(started) / time.Millisecond)
	if millis < 1 {
		millis = 1
	}
	return millis, true
}
