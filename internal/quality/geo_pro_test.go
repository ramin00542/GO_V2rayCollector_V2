package quality

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

func TestResolveGeoEndpoint(t *testing.T) {
	env := func(vals map[string]string) func(string) string {
		return func(k string) string { return vals[k] }
	}
	cases := []struct {
		name         string
		settings     domain.GeoIPSettings
		env          map[string]string
		wantEndpoint string
		wantKey      string
		wantErr      string
	}{
		{
			name:         "https without key",
			settings:     domain.GeoIPSettings{Endpoint: "https://ip-api.com/batch"},
			wantEndpoint: "https://ip-api.com/batch",
		},
		{
			name:     "http without key or opt-in is refused",
			settings: domain.GeoIPSettings{Endpoint: "http://ip-api.com/batch"},
			wantErr:  "allow_insecure_http",
		},
		{
			name:         "http with explicit opt-in",
			settings:     domain.GeoIPSettings{Endpoint: "http://ip-api.com/batch", AllowInsecureHTTP: true},
			wantEndpoint: "http://ip-api.com/batch",
		},
		{
			name:         "pro key upgrades the free endpoint to https pro",
			settings:     domain.GeoIPSettings{Endpoint: "http://ip-api.com/batch", AllowInsecureHTTP: true, APIKeyEnv: "IP_API_KEY"},
			env:          map[string]string{"IP_API_KEY": "  secret-key  "},
			wantEndpoint: "https://pro.ip-api.com/batch",
			wantKey:      "secret-key",
		},
		{
			name:         "empty key falls back to configured endpoint",
			settings:     domain.GeoIPSettings{Endpoint: "http://ip-api.com/batch", AllowInsecureHTTP: true, APIKeyEnv: "IP_API_KEY"},
			env:          map[string]string{"IP_API_KEY": "   "},
			wantEndpoint: "http://ip-api.com/batch",
		},
		{
			name:     "empty key and no opt-in still refuses http",
			settings: domain.GeoIPSettings{Endpoint: "http://ip-api.com/batch", APIKeyEnv: "IP_API_KEY"},
			wantErr:  "allow_insecure_http",
		},
		{
			name:     "key is never sent to a plain http endpoint",
			settings: domain.GeoIPSettings{Endpoint: "http://example.com/batch", AllowInsecureHTTP: true, APIKeyEnv: "IP_API_KEY"},
			env:      map[string]string{"IP_API_KEY": "secret-key"},
			wantErr:  "https",
		},
		{
			name:         "key with a custom https endpoint",
			settings:     domain.GeoIPSettings{Endpoint: "https://geo.example.com/batch", APIKeyEnv: "IP_API_KEY"},
			env:          map[string]string{"IP_API_KEY": "secret-key"},
			wantEndpoint: "https://geo.example.com/batch",
			wantKey:      "secret-key",
		},
	}
	for _, tc := range cases {
		endpoint, key, err := ResolveGeoEndpoint(tc.settings, env(tc.env))
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%s: err = %v, want mention of %q", tc.name, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error: %v", tc.name, err)
			continue
		}
		if endpoint != tc.wantEndpoint || key != tc.wantKey {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", tc.name, endpoint, key, tc.wantEndpoint, tc.wantKey)
		}
	}
}

func TestGeoURLKeepsFieldsAndEscapesKey(t *testing.T) {
	got, err := geoURL("https://pro.ip-api.com/batch?foo=1", "a b&c")
	if err != nil {
		t.Fatalf("geoURL: %v", err)
	}
	if !strings.Contains(got, "foo=1") || !strings.Contains(got, "fields="+strings.ReplaceAll(geoFields, ",", "%2C")) {
		t.Fatalf("geoURL dropped existing params or fields: %s", got)
	}
	if strings.Contains(got, "a b&c") || !strings.Contains(got, "key=a+b%26c") && !strings.Contains(got, "key=a%20b%26c") {
		t.Fatalf("key not escaped: %s", got)
	}
	plain, err := geoURL("http://ip-api.com/batch", "")
	if err != nil || strings.Contains(plain, "key=") {
		t.Fatalf("keyless url = %s (err %v)", plain, err)
	}
}

func TestGeoClientSendsProKeyOverHTTPS(t *testing.T) {
	var gotKey, gotFields, gotMethod string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.URL.Query().Get("key")
		gotFields = r.URL.Query().Get("fields")
		gotMethod = r.Method
		_, _ = w.Write([]byte(`[{"status":"success","query":"1.1.1.1","countryCode":"DE","proxy":false,"hosting":true}]`))
	}))
	defer server.Close()

	store := &IntelStore{Data: IntelData{IPs: map[string]*IPInfo{}, Hosts: map[string]*HostEntry{}}}
	client := &GeoClient{Endpoint: server.URL + "/batch", Key: "k3y", HTTP: server.Client(), MaxBatches: 1}
	done, err := client.Lookup(context.Background(), store, []string{"1.1.1.1"}, time.Now().UTC())
	if err != nil || done != 1 {
		t.Fatalf("https pro lookup: done=%d err=%v", done, err)
	}
	if gotMethod != http.MethodPost || gotKey != "k3y" || !strings.Contains(gotFields, "proxy") || !strings.Contains(gotFields, "hosting") {
		t.Fatalf("request method=%s key=%q fields=%q", gotMethod, gotKey, gotFields)
	}
	if info := store.Data.IPs["1.1.1.1"]; info == nil || info.Country != "DE" || !info.Hosting || !info.GeoOK {
		t.Fatalf("stored info = %+v", info)
	}
}

func TestGeoClientRefusesPlainHTTPWhenKeySet(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
	}))
	defer server.Close()

	store := &IntelStore{Data: IntelData{IPs: map[string]*IPInfo{}, Hosts: map[string]*HostEntry{}}}
	client := &GeoClient{Endpoint: server.URL, Key: "secret", AllowInsecureHTTP: true, MaxBatches: 1}
	if _, err := client.Lookup(context.Background(), store, []string{"1.1.1.1"}, time.Now().UTC()); err == nil {
		t.Fatal("lookup with key over plain HTTP must fail")
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("plain HTTP server received %d requests with a key set; want 0", got)
	}
}

// TestPipelineUsesProEndpointFromEnv wires APIKeyEnv through Run: with the
// key present the pipeline notes that it switched to the HTTPS Pro endpoint.
func TestPipelineUsesProEndpointFromEnv(t *testing.T) {
	enabled := true
	paths := config.DefaultPaths(t.TempDir())
	settings := domain.CollectorSettings{Quality: domain.QualitySettings{
		Enabled: &enabled,
		GeoIP: domain.GeoIPSettings{
			Endpoint:          "http://ip-api.com/batch",
			AllowInsecureHTTP: true,
			APIKeyEnv:         "IP_API_KEY",
		},
	}}
	cdnScanner, cdnClient := offlineCDN(t, "104.16.0.0/24\n")
	opts := Options{
		Paths: paths, Settings: settings, Now: time.Now().UTC(),
		CDNScanner: cdnScanner, CDNHTTPClient: cdnClient,
		ListHTTPClient: offlineLists("", ""),
		RiskHTTPClient: offlineRisk("Residential", 0, "no"),
		Getenv: func(k string) string {
			if k == "IP_API_KEY" {
				return "test-key"
			}
			return ""
		},
		Logf: t.Logf,
	}
	summary, err := Run(context.Background(), state.Data{Entries: map[string]state.Entry{}}, opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	found := false
	for _, note := range summary.Notes {
		if strings.Contains(note, "HTTPS Pro endpoint") && strings.Contains(note, "IP_API_KEY") {
			found = true
		}
		if strings.Contains(note, "GeoIP skipped") {
			t.Fatalf("geoip must not be skipped with a key: %v", summary.Notes)
		}
	}
	if !found {
		t.Fatalf("no Pro endpoint note in %v", summary.Notes)
	}
}
