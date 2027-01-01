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
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// IPInfo is the cached intelligence for one server IP.
type IPInfo struct {
	Country string `json:"cc,omitempty"`
	ISP     string `json:"isp,omitempty"`
	Org     string `json:"org,omitempty"`
	AS      string `json:"as,omitempty"`
	// ASNCountry is the registration country of the ASN (Team Cymru),
	// used only as a mismatch signal against Country.
	ASNCountry   string    `json:"asn_cc,omitempty"`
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

// MarshalJSON writes the optional timestamps only when they are set.
// time.Time does not honour omitempty, so a plain struct wrote
// "0001-01-01T00:00:00Z" for every unset field; at 26k cached IPs the two
// usually-unset stamps (dnsbl_at, rk_at) cost about 1.6 MB of ipintel.json.
// Older files that still carry the zero values decode unchanged.
func (i IPInfo) MarshalJSON() ([]byte, error) {
	type ipAlias IPInfo
	type wire struct {
		ipAlias
		GeoCheckedAt   *time.Time `json:"geo_at,omitempty"`
		DNSBLCheckedAt *time.Time `json:"dnsbl_at,omitempty"`
		RiskAt         *time.Time `json:"rk_at,omitempty"`
	}
	w := wire{ipAlias: ipAlias(i)}
	set := func(t time.Time) *time.Time {
		if t.IsZero() {
			return nil
		}
		return &t
	}
	w.GeoCheckedAt = set(i.GeoCheckedAt)
	w.DNSBLCheckedAt = set(i.DNSBLCheckedAt)
	w.RiskAt = set(i.RiskAt)
	return json.Marshal(w)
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
		if entry == nil || now.Sub(entry.ResolvedAt) > maxAge {
			delete(s.Data.Hosts, host)
		}
	}
	for ip, info := range s.Data.IPs {
		if info == nil || (now.Sub(info.GeoCheckedAt) > maxAge && now.Sub(info.DNSBLCheckedAt) > maxAge) {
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
		if entry, ok := s.Data.Hosts[host]; ok && entry != nil && now.Sub(entry.ResolvedAt) < ttl {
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
		// Acquire the slot without blocking past the context: a full
		// semaphore used to hold dispatch (and the phase) hostage
		// until a worker finished, whatever the budget said.
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			goto resolved
		}
		wg.Add(1)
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
			// Only authoritative negatives (NXDOMAIN / no such host) are
			// cached for the full ttl. Timeouts, SERVFAIL, refused and
			// other transient failures are deliberately NOT stored, so a
			// momentary resolver hiccup does not make the host look dead
			// for the whole ttl; the next run simply asks again.
			if err != nil && !isPermanentLookupFailure(err) {
				return
			}
			s.Data.Hosts[host] = &HostEntry{IP: chosen, ResolvedAt: now}
			if chosen != "" {
				result[host] = chosen
			}
		}(host)
	}
resolved:
	wg.Wait()
	return result
}

// isPermanentLookupFailure reports whether err means the name definitively
// does not exist, as opposed to a temporary resolver failure.
func isPermanentLookupFailure(err error) bool {
	var dnsErr *net.DNSError
	return errors.As(err, &dnsErr) && dnsErr.IsNotFound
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

// ValidateGeoEndpoint checks the GeoIP endpoint URL. HTTPS is always
// accepted; plain HTTP is only accepted when allowInsecureHTTP is set.
func ValidateGeoEndpoint(endpoint string, allowInsecureHTTP bool) error {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid geoip endpoint %q", endpoint)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if allowInsecureHTTP {
			return nil
		}
		return fmt.Errorf("geoip endpoint %q uses plain HTTP; use HTTPS or set geoip.allow_insecure_http", endpoint)
	default:
		return fmt.Errorf("geoip endpoint %q must use https", endpoint)
	}
}

// geoFields lists the ip-api fields the lookup needs.
const geoFields = "status,message,countryCode,isp,org,as,proxy,hosting,mobile,query"

// ResolveGeoEndpoint returns the geoip endpoint and API key to use for a
// settings block. A key read from the environment variable named by
// APIKeyEnv switches the request to the HTTPS Pro endpoint
// (https://pro.ip-api.com/batch) even when the configured endpoint is the
// free HTTP one; in that case plain HTTP is refused. Without a key the
// configured endpoint is validated as before: HTTPS always, HTTP only when
// AllowInsecureHTTP is set.
func ResolveGeoEndpoint(settings domain.GeoIPSettings, getenv func(string) string) (endpoint, key string, err error) {
	endpoint = strings.TrimSpace(settings.Endpoint)
	if settings.APIKeyEnv != "" && getenv != nil {
		key = strings.TrimSpace(getenv(settings.APIKeyEnv))
	}
	if key == "" {
		if err := ValidateGeoEndpoint(endpoint, settings.AllowInsecureHTTP); err != nil {
			return "", "", err
		}
		return endpoint, "", nil
	}
	if u, perr := url.Parse(endpoint); perr == nil && strings.EqualFold(u.Hostname(), "ip-api.com") {
		u.Scheme = "https"
		u.Host = "pro.ip-api.com"
		endpoint = u.String()
	}
	if err := ValidateGeoEndpoint(endpoint, false); err != nil {
		return "", "", fmt.Errorf("%w (an ip-api Pro key is only sent over https)", err)
	}
	return endpoint, key, nil
}

// geoURL builds the batch URL with the fields list and, for ip-api Pro, the
// key. Existing query parameters on the configured endpoint are kept.
func geoURL(endpoint, key string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("fields", geoFields)
	if key != "" {
		q.Set("key", key)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// GeoClient queries the ip-api.com batch endpoint (free tier: 100 IPs per
// request, 15 requests per minute, HTTP only; Pro: HTTPS with a key).
type GeoClient struct {
	Endpoint   string
	HTTP       *http.Client
	MaxBatches int
	// Key is an optional ip-api Pro key. When set, Endpoint must be https
	// and the key is sent as the "key" query parameter.
	Key string
	// AllowInsecureHTTP permits an http:// Endpoint; see
	// domain.GeoIPSettings.AllowInsecureHTTP. It is ignored when Key is set.
	AllowInsecureHTTP bool
	// Spacing between batches; 4s keeps us under 15 requests/minute.
	Spacing time.Duration
	Sleep   func(ctx context.Context, d time.Duration) error
	// LookupTXT resolves TXT records (ASN country via Team Cymru);
	// nil uses the system resolver. Failures leave ASNCountry empty.
	LookupTXT func(ctx context.Context, name string) ([]string, error)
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

// endpointError validates Endpoint; a Pro key disables the plain HTTP opt-in
// so the key is never sent in clear text.
func (c *GeoClient) endpointError() error {
	return ValidateGeoEndpoint(c.Endpoint, c.AllowInsecureHTTP && c.Key == "")
}

// Lookup resolves countries for the IPs (in order) and stores them in the
// intel store. It stops early on rate limits, returning how many were done.
func (c *GeoClient) Lookup(ctx context.Context, store *IntelStore, ips []string, now time.Time) (int, error) {
	if err := c.endpointError(); err != nil {
		return 0, err
	}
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
		c.fillASNCountry(ctx, store, rows)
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
	if err := c.endpointError(); err != nil {
		return nil, 0, 0, err
	}
	body, _ := json.Marshal(ips)
	endpoint, err := geoURL(c.Endpoint, c.Key)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("invalid geoip endpoint")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		// The error text can echo the URL, which carries the key.
		return nil, 0, 0, fmt.Errorf("geoip request: %s", redactKey(err.Error(), c.Key))
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		// *url.Error includes the full URL; never let the key travel with it.
		return nil, 0, 0, fmt.Errorf("geoip request: %s", redactKey(err.Error(), c.Key))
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

// asnNumber extracts the AS number from an ip-api "as" field
// ("AS14618 Amazon.com, Inc." -> "14618").
func asnNumber(as string) string {
	fields := strings.Fields(as)
	if len(fields) == 0 || !strings.HasPrefix(strings.ToUpper(fields[0]), "AS") {
		return ""
	}
	num := fields[0][2:]
	for _, r := range num {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return num
}

// parseASNCountry reads the country field of a Team Cymru ASN TXT answer
// ("14618 | US | arin | 2004-08-03 | AMAZON - Amazon.com, Inc., US").
func parseASNCountry(txts []string) string {
	for _, txt := range txts {
		parts := strings.Split(txt, "|")
		if len(parts) < 2 {
			continue
		}
		cc := strings.ToUpper(strings.TrimSpace(parts[1]))
		if len(cc) == 2 && cc[0] >= 'A' && cc[0] <= 'Z' && cc[1] >= 'A' && cc[1] <= 'Z' {
			return cc
		}
	}
	return ""
}

// fillASNCountry looks up the registration country of each distinct ASN in
// the batch (one TXT query per ASN, cached in the store rows).
func (c *GeoClient) fillASNCountry(ctx context.Context, store *IntelStore, rows []ipAPIRow) {
	lookup := c.LookupTXT
	if lookup == nil {
		lookup = net.DefaultResolver.LookupTXT
	}
	seen := map[string]string{}
	for _, row := range rows {
		if row.Status != "success" {
			continue
		}
		num := asnNumber(row.AS)
		if num == "" {
			continue
		}
		cc, ok := seen[num]
		if !ok {
			lookupCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			txts, err := lookup(lookupCtx, "AS"+num+".asn.cymru.com")
			cancel()
			if err == nil {
				cc = parseASNCountry(txts)
			}
			seen[num] = cc
		}
		if cc != "" {
			if info := store.Data.IPs[row.Query]; info != nil {
				info.ASNCountry = cc
			}
		}
	}
}

// ASNCountryMismatch reports whether the ASN registration country differs
// from the IP country. It is a weak signal only (anycast, leased ranges
// and multinational ISPs mismatch legitimately), never a verdict.
func (info *IPInfo) ASNCountryMismatch() bool {
	return info != nil && info.ASNCountry != "" && info.Country != "" &&
		!strings.EqualFold(info.ASNCountry, info.Country)
}

// DNSBL kinds. A listing means different things per list, so the kind is
// kept with the zone:
//   - abuse: the IP was seen abusing (spam, attacks, brute force)
//   - proxy: the IP is a known proxy/Tor/anonymizer exit
//   - advisory: an infrastructure observation (no reverse DNS, dynamic
//     range, backscatter); it never makes an IP "dirty" by itself
const (
	DNSBLAbuse    = "abuse"
	DNSBLProxy    = "proxy"
	DNSBLAdvisory = "advisory"
)

// dnsblKinds classifies known zones. Zones that need registration or an
// API key (SpamRATS, Barracuda, Abusix, Spamhaus public mirrors) are
// classified here for operators who configure them with their own key,
// but they are not in the default zone list: their terms require an API
// key / registered resolver and forbid shared-hosting query sources such
// as CI runners.
var dnsblKinds = map[string]string{
	"bl.spamcop.net":         DNSBLAbuse,
	"psbl.surriel.com":       DNSBLAbuse,
	"bl.blocklist.de":        DNSBLAbuse,
	"bl.0spam.org":           DNSBLAbuse,
	"dnsbl.spfbl.net":        DNSBLAbuse,
	"dnsbl.dronebl.org":      DNSBLProxy,
	"tor.dan.me.uk":          DNSBLProxy,
	"ips.backscatterer.org":  DNSBLAdvisory,
	"noptr.spamrats.com":     DNSBLAdvisory,
	"dyna.spamrats.com":      DNSBLAdvisory,
	"spam.spamrats.com":      DNSBLAbuse,
	"auth.spamrats.com":      DNSBLAbuse,
	"b.barracudacentral.org": DNSBLAbuse,
	"dnsbl-1.uceprotect.net": DNSBLAbuse,
}

// DNSBLKindOf returns the kind of a zone; unknown zones count as abuse
// (the conservative reading of a listing).
func DNSBLKindOf(zone string) string {
	if kind, ok := dnsblKinds[strings.ToLower(strings.TrimSpace(zone))]; ok {
		return kind
	}
	return DNSBLAbuse
}

// ListedKinds returns the kinds of the lists this IP is on.
func (info *IPInfo) ListedKinds() []string {
	if info == nil || len(info.Listed) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var kinds []string
	for _, zone := range info.Listed {
		kind := DNSBLKindOf(zone)
		if !seen[kind] {
			seen[kind] = true
			kinds = append(kinds, kind)
		}
	}
	sort.Strings(kinds)
	return kinds
}

// FlaggedListing reports an abuse or proxy listing. Advisory listings
// alone never flag an IP.
func (info *IPInfo) FlaggedListing() bool {
	if info == nil {
		return false
	}
	for _, zone := range info.Listed {
		if DNSBLKindOf(zone) != DNSBLAdvisory {
			return true
		}
	}
	return false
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
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			goto checkedAll
		}
		checked++
		wg.Add(1)
		go func(ip string, info *IPInfo) {
			defer wg.Done()
			defer func() { <-sem }()
			listed, complete := c.Check(ctx, ip, zones)
			mu.Lock()
			defer mu.Unlock()
			if complete {
				info.Listed = listed
			}
			// An incomplete check (timeout, cancelled budget) keeps
			// the previous listings: replacing them with a partial
			// answer could mark a listed IP clean for this run.
			info.DNSBLComplete = complete
			info.DNSBLCheckedAt = now
		}(ip, info)
	}
checkedAll:
	wg.Wait()
	return checked
}

// DefaultLookupHost uses the system resolver.
func DefaultLookupHost(ctx context.Context, host string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, host)
}
