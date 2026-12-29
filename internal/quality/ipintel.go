package quality

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// IPInfo is the cached intelligence for one server IP.
type IPInfo struct {
	Country      string    `json:"cc,omitempty"`
	ISP          string    `json:"isp,omitempty"`
	Org          string    `json:"org,omitempty"`
	AS           string    `json:"as,omitempty"`
	Proxy        bool      `json:"proxy,omitempty"`
	Hosting      bool      `json:"hosting,omitempty"`
	Mobile       bool      `json:"mobile,omitempty"`
	GeoV         int       `json:"geo_v,omitempty"`
	GeoOK        bool      `json:"geo_ok,omitempty"`
	GeoCheckedAt time.Time `json:"geo_at,omitempty"`

	Listed         []string  `json:"listed,omitempty"`
	DNSBLComplete  bool      `json:"dnsbl_complete,omitempty"`
	DNSBLCheckedAt time.Time `json:"dnsbl_at,omitempty"`

	// proxycheck.io verdict for strict candidates.
	RiskType    string    `json:"rk_type,omitempty"`
	Risk        int       `json:"rk,omitempty"`
	RiskVPN     bool      `json:"rk_vpn,omitempty"`
	RiskProxy   bool      `json:"rk_proxy,omitempty"`
	RiskAttacks int       `json:"rk_attacks,omitempty"`
	RiskAt      time.Time `json:"rk_at,omitempty"`

	// Set each run from the public range lists (not saved).
	InDatacenterList bool `json:"-"`
	InVPNList        bool `json:"-"`
}

// HostEntry caches a DNS resolution.
type HostEntry struct {
	IP         string    `json:"ip,omitempty"`
	ResolvedAt time.Time `json:"at"`
}

// IntelData is persisted in data/state/ipintel.json.
type IntelData struct {
	IPs   map[string]*IPInfo    `json:"ips"`
	Hosts map[string]*HostEntry `json:"hosts"`
	// RiskQuota counts proxycheck.io lookups per UTC day.
	RiskQuota RiskQuota `json:"risk_quota,omitempty"`
}

// RiskQuota is the number of risk lookups used on Day (YYYY-MM-DD, UTC).
type RiskQuota struct {
	Day  string `json:"day,omitempty"`
	Used int    `json:"used,omitempty"`
}

// IntelStore persists IntelData.
type IntelStore struct {
	path string
	Data IntelData
}

// OpenIntel loads the cache, starting empty when missing or unreadable.
func OpenIntel(path string) *IntelStore {
	store := &IntelStore{path: path, Data: IntelData{IPs: map[string]*IPInfo{}, Hosts: map[string]*HostEntry{}}}
	content, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(content, &store.Data)
	}
	if store.Data.IPs == nil {
		store.Data.IPs = map[string]*IPInfo{}
	}
	if store.Data.Hosts == nil {
		store.Data.Hosts = map[string]*HostEntry{}
	}
	return store
}

// Save writes the cache.
func (s *IntelStore) Save() error { return writeJSONAtomic(s.path, s.Data, false) }

// Prune drops entries older than the given age.
func (s *IntelStore) Prune(now time.Time, maxAge time.Duration) {
	for host, entry := range s.Data.Hosts {
		if now.Sub(entry.ResolvedAt) > maxAge {
			delete(s.Data.Hosts, host)
		}
	}
	for ip, info := range s.Data.IPs {
		if now.Sub(info.GeoCheckedAt) > maxAge && now.Sub(info.DNSBLCheckedAt) > maxAge {
			delete(s.Data.IPs, ip)
		}
	}
}

// LookupIPFunc resolves a host name.
type LookupIPFunc func(ctx context.Context, host string) ([]net.IP, error)

// ResolveHosts fills the host cache for the given hosts (IP literals are
// returned directly). Entries younger than ttl are reused.
func (s *IntelStore) ResolveHosts(ctx context.Context, hosts []string, lookup LookupIPFunc, ttl time.Duration, now time.Time) map[string]string {
	result := map[string]string{}
	var pending []string
	for _, host := range hosts {
		clean := strings.Trim(host, "[]")
		if ip := net.ParseIP(clean); ip != nil {
			result[host] = ip.String()
			continue
		}
		if entry, ok := s.Data.Hosts[host]; ok && now.Sub(entry.ResolvedAt) < ttl {
			if entry.IP != "" {
				result[host] = entry.IP
			}
			continue
		}
		pending = append(pending, host)
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 32)
	for _, host := range pending {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(host string) {
			defer wg.Done()
			defer func() { <-sem }()
			lookupCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			ips, err := lookup(lookupCtx, host)
			chosen := ""
			if err == nil {
				chosen = pickIP(ips)
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil && ctx.Err() != nil {
				return
			}
			s.Data.Hosts[host] = &HostEntry{IP: chosen, ResolvedAt: now}
			if chosen != "" {
				result[host] = chosen
			}
		}(host)
	}
	wg.Wait()
	return result
}

func pickIP(ips []net.IP) string {
	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil && isPublic(v4) {
			return v4.String()
		}
	}
	for _, ip := range ips {
		if isPublic(ip) {
			return ip.String()
		}
	}
	return ""
}

func isPublic(ip net.IP) bool {
	return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsMulticast())
}

// DefaultLookup uses the system resolver.
func DefaultLookup(ctx context.Context, host string) ([]net.IP, error) {
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, addr := range addrs {
		ips = append(ips, addr.IP)
	}
	return ips, nil
}

// GeoClient queries the ip-api.com batch endpoint (free tier: 100 IPs per
// request, 15 requests per minute, HTTP only).
type GeoClient struct {
	Endpoint   string
	HTTP       *http.Client
	MaxBatches int
	// Spacing between batches; 4s keeps us under 15 requests/minute.
	Spacing time.Duration
	Sleep   func(ctx context.Context, d time.Duration) error
}

type ipAPIRow struct {
	Status      string `json:"status"`
	Message     string `json:"message"`
	CountryCode string `json:"countryCode"`
	ISP         string `json:"isp"`
	Org         string `json:"org"`
	AS          string `json:"as"`
	Proxy       bool   `json:"proxy"`
	Hosting     bool   `json:"hosting"`
	Mobile      bool   `json:"mobile"`
	Query       string `json:"query"`
}

// ErrRateLimited is returned when the API refuses more requests.
var ErrRateLimited = errors.New("geoip rate limited")

// Lookup resolves countries for the IPs (in order) and stores them in the
// intel store. It stops early on rate limits, returning how many were done.
func (c *GeoClient) Lookup(ctx context.Context, store *IntelStore, ips []string, now time.Time) (int, error) {
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: 15 * time.Second}
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = sleepContext
	}
	done := 0
	for batch := 0; batch*100 < len(ips) && batch < c.MaxBatches; batch++ {
		if batch > 0 && c.Spacing > 0 {
			if err := sleep(ctx, c.Spacing); err != nil {
				return done, err
			}
		}
		end := (batch + 1) * 100
		if end > len(ips) {
			end = len(ips)
		}
		chunk := ips[batch*100 : end]
		rows, remaining, resetIn, err := c.query(ctx, chunk)
		if err != nil {
			return done, err
		}
		for _, row := range rows {
			info := store.Data.IPs[row.Query]
			if info == nil {
				info = &IPInfo{}
				store.Data.IPs[row.Query] = info
			}
			info.GeoCheckedAt = now
			info.GeoOK = row.Status == "success"
			info.GeoV = geoFieldsVersion
			if info.GeoOK {
				info.Country = strings.ToUpper(row.CountryCode)
				info.ISP = row.ISP
				info.Org = row.Org
				info.AS = row.AS
				info.Proxy = row.Proxy
				info.Hosting = row.Hosting
				info.Mobile = row.Mobile
			}
			done++
		}
		if remaining == 0 && end < len(ips) {
			if resetIn <= 0 || resetIn > 60 {
				return done, ErrRateLimited
			}
			if err := sleep(ctx, time.Duration(resetIn+1)*time.Second); err != nil {
				return done, err
			}
		}
	}
	return done, nil
}

func (c *GeoClient) query(ctx context.Context, ips []string) ([]ipAPIRow, int, int, error) {
	body, _ := json.Marshal(ips)
	endpoint := c.Endpoint + "?fields=status,message,countryCode,isp,org,as,proxy,hosting,mobile,query"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, 0, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, 0, 0, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusTooManyRequests {
		return nil, 0, 0, ErrRateLimited
	}
	if response.StatusCode != http.StatusOK {
		return nil, 0, 0, fmt.Errorf("geoip HTTP %d", response.StatusCode)
	}
	var rows []ipAPIRow
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&rows); err != nil {
		return nil, 0, 0, fmt.Errorf("decode geoip: %w", err)
	}
	remaining, err := strconv.Atoi(response.Header.Get("X-Rl"))
	if err != nil {
		remaining = -1
	}
	resetIn, _ := strconv.Atoi(response.Header.Get("X-Ttl"))
	return rows, remaining, resetIn, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// LookupHostFunc resolves a DNS name to addresses (DNSBL queries).
type LookupHostFunc func(ctx context.Context, host string) ([]string, error)

// DNSBLChecker queries DNS-based block lists.
type DNSBLChecker struct {
	Zones   []string
	Timeout time.Duration
	Lookup  LookupHostFunc
}

type dnsblAnswer int

const (
	dnsblClean dnsblAnswer = iota
	dnsblListed
	dnsblUnknown
)

func (c *DNSBLChecker) query(ctx context.Context, reversed, zone string) dnsblAnswer {
	lookupCtx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	addrs, err := c.Lookup(lookupCtx, reversed+"."+zone)
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return dnsblClean
		}
		return dnsblUnknown
	}
	for _, addr := range addrs {
		// 127.0.0.x is a listing; 127.255.255.x is a refusal (for example
		// Spamhaus answering an open resolver) and anything else is noise.
		if strings.HasPrefix(addr, "127.0.0.") || strings.HasPrefix(addr, "127.0.1.") {
			return dnsblListed
		}
	}
	return dnsblUnknown
}

// WorkingZones returns the zones that answer their standard test entry
// (127.0.0.2) as listed, so broken or refusing lists are skipped this run.
func (c *DNSBLChecker) WorkingZones(ctx context.Context) []string {
	var zones []string
	for _, zone := range c.Zones {
		if c.query(ctx, "2.0.0.127", zone) == dnsblListed {
			zones = append(zones, zone)
		}
	}
	return zones
}

// Check queries every zone for an IPv4 address. complete is false when any
// zone could not be queried; IPv6 addresses are never complete.
func (c *DNSBLChecker) Check(ctx context.Context, ip string, zones []string) (listed []string, complete bool) {
	parsed := net.ParseIP(ip).To4()
	if parsed == nil || len(zones) == 0 {
		return nil, false
	}
	reversed := fmt.Sprintf("%d.%d.%d.%d", parsed[3], parsed[2], parsed[1], parsed[0])
	complete = true
	for _, zone := range zones {
		switch c.query(ctx, reversed, zone) {
		case dnsblListed:
			listed = append(listed, zone)
		case dnsblUnknown:
			complete = false
		}
	}
	sort.Strings(listed)
	return listed, complete
}

// CheckAll runs DNSBL checks for the IPs with bounded concurrency, reusing
// cached answers younger than ttl.
func (c *DNSBLChecker) CheckAll(ctx context.Context, store *IntelStore, ips []string, zones []string, ttl time.Duration, now time.Time, limit int) int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)
	checked := 0
	for _, ip := range ips {
		mu.Lock()
		info := store.Data.IPs[ip]
		if info == nil {
			info = &IPInfo{}
			store.Data.IPs[ip] = info
		}
		fresh := info.DNSBLComplete && now.Sub(info.DNSBLCheckedAt) < ttl
		mu.Unlock()
		if fresh {
			continue
		}
		if checked >= limit || ctx.Err() != nil {
			break
		}
		checked++
		wg.Add(1)
		sem <- struct{}{}
		go func(ip string, info *IPInfo) {
			defer wg.Done()
			defer func() { <-sem }()
			listed, complete := c.Check(ctx, ip, zones)
			mu.Lock()
			defer mu.Unlock()
			info.Listed = listed
			info.DNSBLComplete = complete
			info.DNSBLCheckedAt = now
		}(ip, info)
	}
	wg.Wait()
	return checked
}

// DefaultLookupHost uses the system resolver.
func DefaultLookupHost(ctx context.Context, host string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, host)
}
