package quality

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestValidateGeoEndpoint(t *testing.T) {
	cases := []struct {
		endpoint string
		allow    bool
		wantErr  bool
	}{
		{"https://ip-api.com/batch", false, false},
		{"https://ip-api.com/batch", true, false},
		{"http://ip-api.com/batch", false, true},
		{"http://ip-api.com/batch", true, false},
		{"http://127.0.0.1:8080/batch", false, true},
		{"ftp://ip-api.com/batch", true, true},
		{"", false, true},
		{"https://", false, true},
		{"://bad", true, true},
	}
	for _, tc := range cases {
		err := ValidateGeoEndpoint(tc.endpoint, tc.allow)
		if (err != nil) != tc.wantErr {
			t.Errorf("ValidateGeoEndpoint(%q, %v) = %v; wantErr %v", tc.endpoint, tc.allow, err, tc.wantErr)
		}
	}
}

// TestGeoClientRefusesPlainHTTPByDefault makes sure a plain-HTTP endpoint is
// rejected by default and never contacted, while the explicit opt-in still
// works.
func TestGeoClientRefusesPlainHTTPByDefault(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`[{"status":"success","query":"1.1.1.1","countryCode":"AU"}]`))
	}))
	defer server.Close()

	store := &IntelStore{Data: IntelData{IPs: map[string]*IPInfo{}, Hosts: map[string]*HostEntry{}}}
	now := time.Now().UTC()

	client := &GeoClient{Endpoint: server.URL, MaxBatches: 1}
	if _, err := client.Lookup(context.Background(), store, []string{"1.1.1.1"}, now); err == nil || !strings.Contains(err.Error(), "allow_insecure_http") {
		t.Fatalf("plain HTTP endpoint error = %v; want refusal mentioning allow_insecure_http", err)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("server received %d requests; want 0", got)
	}

	client.AllowInsecureHTTP = true
	if done, err := client.Lookup(context.Background(), store, []string{"1.1.1.1"}, now); err != nil || done != 1 {
		t.Fatalf("opted-in lookup: done=%d err=%v", done, err)
	}
	if info := store.Data.IPs["1.1.1.1"]; info == nil || info.Country != "AU" {
		t.Fatalf("stored info = %+v", info)
	}
}

// TestGeoClientHTTPSWorksWithoutOptIn checks that an https endpoint is
// accepted without AllowInsecureHTTP.
func TestGeoClientHTTPSWorksWithoutOptIn(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"status":"success","query":"1.1.1.1","countryCode":"DE"}]`))
	}))
	defer server.Close()

	store := &IntelStore{Data: IntelData{IPs: map[string]*IPInfo{}, Hosts: map[string]*HostEntry{}}}
	client := &GeoClient{Endpoint: server.URL, MaxBatches: 1, HTTP: server.Client()}
	done, err := client.Lookup(context.Background(), store, []string{"1.1.1.1"}, time.Now().UTC())
	if err != nil || done != 1 {
		t.Fatalf("https lookup: done=%d err=%v", done, err)
	}
	if info := store.Data.IPs["1.1.1.1"]; info == nil || info.Country != "DE" {
		t.Fatalf("stored info = %+v", info)
	}
}
