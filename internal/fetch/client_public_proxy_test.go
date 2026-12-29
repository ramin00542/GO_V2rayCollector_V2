package fetch

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func publicLookup(ip string) func(context.Context, string) ([]net.IPAddr, error) {
	return func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP(ip)}}, nil
	}
}

// TestPublicOnlyWithProxyRejectsNonPublicTarget checks that PublicOnly is
// still enforced when an HTTP proxy is configured (the dialer hook is bypassed
// in that case because the proxy makes the connection).
func TestPublicOnlyWithProxyRejectsNonPublicTarget(t *testing.T) {
	var proxyHits int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&proxyHits, 1)
		_, _ = w.Write([]byte("proxied"))
	}))
	defer proxy.Close()

	cfg := DefaultConfig()
	cfg.PublicOnly = true
	cfg.Retries = 0
	cfg.ProxyURL = proxy.URL
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client.lookupIP = publicLookup("93.184.216.34")

	for _, target := range []string{
		"http://127.0.0.1:8080/x",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/x",
		"http://localhost:9000/x",
		"http://[::1]/x",
	} {
		if _, err := client.Get(context.Background(), target, nil); !errors.Is(err, ErrNonPublicAddress) {
			t.Errorf("Get(%s) error = %v; want ErrNonPublicAddress", target, err)
		}
	}
	if hits := atomic.LoadInt32(&proxyHits); hits != 0 {
		t.Fatalf("proxy received %d requests for non-public targets; want 0", hits)
	}
}

// TestPublicOnlyWithProxyRejectsPrivateDNS checks the hostname resolution
// check: a public-looking name resolving to a private address is refused
// before it reaches the proxy.
func TestPublicOnlyWithProxyRejectsPrivateDNS(t *testing.T) {
	var proxyHits int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&proxyHits, 1)
		_, _ = w.Write([]byte("proxied"))
	}))
	defer proxy.Close()

	cfg := DefaultConfig()
	cfg.PublicOnly = true
	cfg.Retries = 0
	cfg.ProxyURL = proxy.URL
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client.lookupIP = publicLookup("10.1.2.3")

	if _, err := client.Get(context.Background(), "http://internal.example/x", nil); !errors.Is(err, ErrNonPublicAddress) {
		t.Fatalf("error = %v; want ErrNonPublicAddress", err)
	}
	// A DNS failure must fail closed too.
	client.lookupIP = func(context.Context, string) ([]net.IPAddr, error) {
		return nil, errors.New("nxdomain")
	}
	if _, err := client.Get(context.Background(), "http://missing.example/x", nil); !errors.Is(err, ErrNonPublicAddress) {
		t.Fatalf("DNS error: got %v; want ErrNonPublicAddress", err)
	}
	if hits := atomic.LoadInt32(&proxyHits); hits != 0 {
		t.Fatalf("proxy received %d requests; want 0", hits)
	}
}

// TestPublicOnlyWithProxyAllowsPublicTarget makes sure the guard does not
// block legitimate public targets when a proxy is in use.
func TestPublicOnlyWithProxyAllowsPublicTarget(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("proxied"))
	}))
	defer proxy.Close()

	cfg := DefaultConfig()
	cfg.PublicOnly = true
	cfg.Retries = 0
	cfg.ProxyURL = proxy.URL
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client.lookupIP = publicLookup("93.184.216.34")

	resp, err := client.Get(context.Background(), "http://example.com/list.txt", nil)
	if err != nil {
		t.Fatalf("public target rejected: %v", err)
	}
	if string(resp.Body) != "proxied" {
		t.Fatalf("body = %q", resp.Body)
	}
}

// TestPublicOnlyRejectsRedirectToPrivateTarget checks the redirect hop: a
// public URL that redirects to a private address must be refused.
func TestPublicOnlyRejectsRedirectToPrivateTarget(t *testing.T) {
	var proxyHits int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&proxyHits, 1)
		http.Redirect(w, r, "http://127.0.0.1:8500/secret", http.StatusFound)
	}))
	defer proxy.Close()

	cfg := DefaultConfig()
	cfg.PublicOnly = true
	cfg.Retries = 0
	cfg.ProxyURL = proxy.URL
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client.lookupIP = publicLookup("93.184.216.34")

	_, err = client.Get(context.Background(), "http://public.example/redirect", nil)
	if !errors.Is(err, ErrNonPublicAddress) {
		t.Fatalf("redirect error = %v; want ErrNonPublicAddress", err)
	}
	if hits := atomic.LoadInt32(&proxyHits); hits != 1 {
		t.Fatalf("proxy hits = %d; want 1 (only the first public hop)", hits)
	}
}

// TestPublicOnlyRejectsOtherSchemes makes sure file:// and friends cannot be
// used as a collection URL.
func TestPublicOnlyRejectsOtherSchemes(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PublicOnly = true
	cfg.Retries = 0
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get(context.Background(), "file:///etc/passwd", nil); !errors.Is(err, ErrNonPublicAddress) {
		t.Fatalf("file:// error = %v; want ErrNonPublicAddress", err)
	}
}
