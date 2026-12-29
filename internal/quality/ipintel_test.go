package quality

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeGeoServer answers like ip-api.com/batch and counts requests.
func fakeGeoServer(t *testing.T, remaining string, requests *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(requests, 1)
		if r.Method != http.MethodPost || !strings.Contains(r.URL.RawQuery, "fields=") {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		var ips []string
		if err := json.NewDecoder(r.Body).Decode(&ips); err != nil || len(ips) > 100 {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		rows := []map[string]any{}
		for _, ip := range ips {
			row := map[string]any{"status": "success", "countryCode": "de", "isp": "Example ISP", "org": "Org", "as": "AS1", "query": ip}
			if strings.HasSuffix(ip, ".66") {
				row["proxy"] = true
			}
			if strings.HasSuffix(ip, ".77") {
				row["hosting"] = true
			}
			rows = append(rows, row)
		}
		w.Header().Set("X-Rl", remaining)
		w.Header().Set("X-Ttl", "1")
		_ = json.NewEncoder(w).Encode(rows)
	}))
}

func TestGeoClientBatchesAndCaches(t *testing.T) {
	var requests int32
	server := fakeGeoServer(t, "10", &requests)
	defer server.Close()
	store := OpenIntel(t.TempDir() + "/intel.json")
	ips := []string{}
	for i := 0; i < 150; i++ {
		ips = append(ips, fmt.Sprintf("10.0.%d.%d", i/250, i%250))
	}
	slept := 0
	client := &GeoClient{Endpoint: server.URL, AllowInsecureHTTP: true, MaxBatches: 5, Spacing: time.Second, Sleep: func(ctx context.Context, d time.Duration) error { slept++; return nil }}
	done, err := client.Lookup(context.Background(), store, ips, time.Now())
	if err != nil || done != 150 || requests != 2 || slept != 1 {
		t.Fatalf("done=%d requests=%d slept=%d err=%v", done, requests, slept, err)
	}
	info := store.Data.IPs["10.0.0.5"]
	if info == nil || !info.GeoOK || info.Country != "DE" || info.ISP != "Example ISP" {
		t.Fatalf("unexpected info %+v", info)
	}
}

func TestGeoClientStopsOnRateLimit(t *testing.T) {
	limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer limited.Close()
	client := &GeoClient{Endpoint: limited.URL, AllowInsecureHTTP: true, MaxBatches: 3}
	_, err := client.Lookup(context.Background(), OpenIntel(t.TempDir()+"/x.json"), []string{"1.1.1.1"}, time.Now())
	if err != ErrRateLimited {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	var requests int32
	exhausted := fakeGeoServer(t, "0", &requests)
	defer exhausted.Close()
	waits := []time.Duration{}
	client = &GeoClient{Endpoint: exhausted.URL, AllowInsecureHTTP: true, MaxBatches: 3, Sleep: func(ctx context.Context, d time.Duration) error { waits = append(waits, d); return nil }}
	ips := make([]string, 0, 201)
	for i := 0; i < 201; i++ {
		ips = append(ips, fmt.Sprintf("10.1.%d.%d", i/250, i%250))
	}
	done, err := client.Lookup(context.Background(), OpenIntel(t.TempDir()+"/y.json"), ips, time.Now())
	if err != nil || done != 201 || len(waits) != 2 || waits[0] != 2*time.Second {
		t.Fatalf("expected waits for the X-Ttl reset, got done=%d waits=%v err=%v", done, waits, err)
	}
}

func fakeDNS(listed map[string]bool, refused map[string]bool) LookupHostFunc {
	return func(ctx context.Context, host string) ([]string, error) {
		for zone := range refused {
			if strings.HasSuffix(host, "."+zone) {
				return []string{"127.255.255.254"}, nil
			}
		}
		if listed[host] || strings.HasPrefix(host, "2.0.0.127.") {
			return []string{"127.0.0.2"}, nil
		}
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
}

func TestDNSBLChecker(t *testing.T) {
	checker := &DNSBLChecker{
		Zones:   []string{"good.example", "refuse.example"},
		Timeout: time.Second,
		Lookup:  fakeDNS(map[string]bool{"4.3.2.1.good.example": true}, map[string]bool{"refuse.example": true}),
	}
	zones := checker.WorkingZones(context.Background())
	if len(zones) != 1 || zones[0] != "good.example" {
		t.Fatalf("refusing zone must be dropped: %v", zones)
	}
	listed, complete := checker.Check(context.Background(), "1.2.3.4", zones)
	if !complete || len(listed) != 1 {
		t.Fatalf("1.2.3.4 should be listed: %v %v", listed, complete)
	}
	listed, complete = checker.Check(context.Background(), "5.6.7.8", zones)
	if !complete || len(listed) != 0 {
		t.Fatalf("5.6.7.8 should be clean: %v %v", listed, complete)
	}
	if _, complete := checker.Check(context.Background(), "2001:db8::1", zones); complete {
		t.Fatal("IPv6 can never be confirmed clean")
	}
	timeout := &DNSBLChecker{Zones: zones, Timeout: time.Second, Lookup: func(ctx context.Context, host string) ([]string, error) {
		return nil, &net.DNSError{Err: "timeout", IsTimeout: true}
	}}
	if _, complete := timeout.Check(context.Background(), "5.6.7.8", zones); complete {
		t.Fatal("a timeout leaves the check incomplete")
	}
}

func TestResolveHostsUsesCache(t *testing.T) {
	store := OpenIntel(t.TempDir() + "/intel.json")
	var calls int32
	lookup := func(ctx context.Context, host string) ([]net.IP, error) {
		atomic.AddInt32(&calls, 1)
		if host == "missing.example" {
			return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
		}
		return []net.IP{net.ParseIP("10.0.0.1"), net.ParseIP("2001:db8::5"), net.ParseIP("93.184.216.34")}, nil
	}
	now := time.Now()
	got := store.ResolveHosts(context.Background(), []string{"a.example", "1.2.3.4", "missing.example"}, lookup, time.Hour, now)
	if got["a.example"] != "93.184.216.34" || got["1.2.3.4"] != "1.2.3.4" || got["missing.example"] != "" {
		t.Fatalf("unexpected resolution %v", got)
	}
	store.ResolveHosts(context.Background(), []string{"a.example", "missing.example"}, lookup, time.Hour, now.Add(time.Minute))
	if calls != 2 {
		t.Fatalf("cached hosts must not be looked up again, calls=%d", calls)
	}
}

func TestIPInfoJSONOmitsZeroTimestamps(t *testing.T) {
	raw, err := json.Marshal(IPInfo{Country: "DE", GeoV: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"geo_at"`, `"dnsbl_at"`, `"rk_at"`, "0001-01-01"} {
		if strings.Contains(string(raw), field) {
			t.Errorf("unset %s must be omitted: %s", field, raw)
		}
	}
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	raw, err = json.Marshal(IPInfo{GeoCheckedAt: now, DNSBLCheckedAt: now, RiskAt: now, Proxy: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"geo_at"`, `"dnsbl_at"`, `"rk_at"`} {
		if !strings.Contains(string(raw), field) {
			t.Errorf("set %s must be written: %s", field, raw)
		}
	}
	var decoded IPInfo
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.GeoCheckedAt.Equal(now) || !decoded.DNSBLCheckedAt.Equal(now) || !decoded.RiskAt.Equal(now) || !decoded.Proxy {
		t.Fatalf("round trip lost data: %+v", decoded)
	}
}

func TestIPInfoLegacyZeroTimestampsDecode(t *testing.T) {
	var decoded IPInfo
	legacy := `{"geo_v":2,"geo_at":"2026-12-28T04:05:16Z","dnsbl_at":"0001-01-01T00:00:00Z","rk_at":"0001-01-01T00:00:00Z"}`
	if err := json.Unmarshal([]byte(legacy), &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.DNSBLCheckedAt.IsZero() || !decoded.RiskAt.IsZero() || decoded.GeoCheckedAt.IsZero() {
		t.Fatalf("unexpected decode: %+v", decoded)
	}
}
