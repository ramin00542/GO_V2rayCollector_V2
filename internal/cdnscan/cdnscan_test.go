package cdnscan

import (
	"context"
	"crypto/tls"
	"errors"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseRanges(t *testing.T) {
	got := ParseRanges("# comment\n\n104.16.0.0/13\n 172.64.0.1/13 \n2400:cb00::/32\nnot a range\n10.0.0.0/4\n")
	if len(got) != 2 {
		t.Fatalf("expected 2 IPv4 prefixes, got %v", got)
	}
	if got[0].String() != "104.16.0.0/13" || got[1].String() != "172.64.0.0/13" {
		t.Fatalf("prefixes must be masked: %v", got)
	}
	if len(Fallback()) != len(FallbackRanges) {
		t.Fatalf("every built-in range must parse: %d of %d", len(Fallback()), len(FallbackRanges))
	}
}

func TestFetchRanges(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("104.16.0.0/24\n172.64.0.0/24\n"))
		case "/empty":
			_, _ = w.Write([]byte("<html>nothing here</html>"))
		default:
			http.Error(w, "nope", http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	got, err := FetchRanges(context.Background(), server.Client(), server.URL+"/ok")
	if err != nil || len(got) != 2 {
		t.Fatalf("FetchRanges = %v, %v", got, err)
	}
	for _, path := range []string{"/empty", "/fail"} {
		got, err = FetchRanges(context.Background(), server.Client(), server.URL+path)
		if err == nil || len(got) != len(FallbackRanges) {
			t.Fatalf("%s: expected the built-in list and an error, got %d prefixes, %v", path, len(got), err)
		}
	}
	got, err = FetchRanges(context.Background(), server.Client(), "://bad")
	if err == nil || len(got) != len(FallbackRanges) {
		t.Fatal("a bad URL must fall back")
	}
}

func TestContains(t *testing.T) {
	ranges := ParseRanges("104.16.0.0/13")
	for ip, want := range map[string]bool{"104.16.1.2": true, "104.23.255.254": true, "104.24.0.1": false, "::ffff:104.16.0.9": true, "[104.16.0.9]": true, "cdn.example": false, "": false} {
		if got := Contains(ranges, ip); got != want {
			t.Errorf("Contains(%q) = %v, want %v", ip, got, want)
		}
	}
}

func TestSample(t *testing.T) {
	ranges := ParseRanges("104.16.0.0/24\n172.64.0.0/16")
	ips := Sample(ranges, 200, rand.New(rand.NewSource(1)))
	if len(ips) != 200 {
		t.Fatalf("expected 200 addresses, got %d", len(ips))
	}
	seen := map[netip.Addr]bool{}
	for _, ip := range ips {
		if seen[ip] {
			t.Fatalf("duplicate %s", ip)
		}
		seen[ip] = true
		if !Contains(ranges, ip.String()) {
			t.Fatalf("%s is outside the ranges", ip)
		}
		if raw := ip.As4(); raw[3] == 0 || raw[3] == 255 {
			t.Fatalf("%s ends in .0 or .255", ip)
		}
	}
	// A tiny range caps the sample at half its size.
	if got := Sample(ParseRanges("104.16.0.0/28"), 100, rand.New(rand.NewSource(2))); len(got) > 8 {
		t.Fatalf("a /28 must give at most 8 addresses, got %d", len(got))
	}
	if Sample(nil, 10, rand.New(rand.NewSource(3))) != nil || Sample(ranges, 0, rand.New(rand.NewSource(3))) != nil {
		t.Fatal("empty input must give no sample")
	}
}

// tlsTarget is a local TLS server that stands in for every Cloudflare edge.
func tlsTarget(t *testing.T) (string, *tls.Config) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(server.Close)
	return server.Listener.Addr().String(), &tls.Config{InsecureSkipVerify: true} // #nosec G402 -- local test server
}

func TestScanKeepsHandshakesFastestFirst(t *testing.T) {
	target, config := tlsTarget(t)
	var sni atomic.Value
	config.VerifyConnection = func(state tls.ConnectionState) error {
		sni.Store(state.ServerName)
		return nil
	}
	scanner := &Scanner{
		SNI:         "speed.cloudflare.com",
		Concurrency: 4,
		Timeout:     2 * time.Second,
		TLSConfig:   config,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, _ := net.SplitHostPort(address)
			if port != "443" {
				t.Errorf("default port must be 443, got %s", port)
			}
			switch {
			case strings.HasSuffix(host, ".9"):
				return nil, errors.New("refused")
			case strings.HasSuffix(host, ".2"):
				// The gap must stay well above handshake jitter: under the
				// race detector a local TLS handshake alone can take 60 ms+.
				time.Sleep(300 * time.Millisecond)
			}
			return (&net.Dialer{}).DialContext(ctx, network, target)
		},
	}
	ips := []netip.Addr{netip.MustParseAddr("104.16.0.2"), netip.MustParseAddr("104.16.0.1"), netip.MustParseAddr("104.16.0.9")}
	results := scanner.Scan(context.Background(), ips)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %+v", results)
	}
	if results[0].IP != "104.16.0.1" || results[1].IP != "104.16.0.2" || results[0].Latency < 1 || results[0].Latency > results[1].Latency {
		t.Fatalf("results must be sorted by latency: %+v", results)
	}
	if got, _ := sni.Load().(string); got != "speed.cloudflare.com" {
		t.Fatalf("the handshake must send the configured SNI, got %q", got)
	}
}

func TestScanRejectsFailedHandshakes(t *testing.T) {
	// A plain TCP listener that closes at once: TCP succeeds, TLS fails.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	scanner := &Scanner{SNI: "x.example", Timeout: time.Second, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, listener.Addr().String())
	}}
	if results := scanner.Scan(context.Background(), []netip.Addr{netip.MustParseAddr("104.16.0.1")}); len(results) != 0 {
		t.Fatalf("a failed TLS handshake must not count: %+v", results)
	}
	// Default verification rejects a certificate that does not match SNI.
	target, _ := tlsTarget(t)
	verified := &Scanner{SNI: "speed.cloudflare.com", Timeout: time.Second, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, target)
	}}
	if results := verified.Scan(context.Background(), []netip.Addr{netip.MustParseAddr("104.16.0.1")}); len(results) != 0 {
		t.Fatalf("an unverified certificate must not count: %+v", results)
	}
}

func TestScanStopsAtDeadline(t *testing.T) {
	var dials int32
	scanner := &Scanner{Concurrency: 1, Timeout: time.Second, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		atomic.AddInt32(&dials, 1)
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	ips := Sample(ParseRanges("104.16.0.0/16"), 500, rand.New(rand.NewSource(4)))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()
	scanner.Scan(ctx, ips)
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("scan ignored its deadline: %s", elapsed)
	}
	if n := atomic.LoadInt32(&dials); n > 3 {
		t.Fatalf("scan kept dialing after the deadline: %d dials", n)
	}
}
