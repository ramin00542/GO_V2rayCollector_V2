package web

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestIsLoopbackHost(t *testing.T) {
	cases := map[string]bool{
		"localhost": true,
		"127.0.0.1": true,
		"::1":       true,
		"[::1]":     true,
		"0.0.0.0":   false,
		"":          false,
		"10.0.0.5":  false,
	}
	for host, want := range cases {
		if got := isLoopbackHost(host); got != want {
			t.Errorf("isLoopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestAuthMiddleware(t *testing.T) {
	h := authMiddleware("secret", okHandler())

	tests := []struct {
		name   string
		method string
		path   string
		header map[string]string
		want   int
	}{
		{"health is public", http.MethodGet, "/api/health", nil, http.StatusOK},
		{"page GET without token", http.MethodGet, "/dashboard", nil, http.StatusUnauthorized},
		{"page GET with token", http.MethodGet, "/dashboard", map[string]string{"Authorization": "Bearer secret"}, http.StatusOK},
		{"reports without token", http.MethodGet, "/reports/", nil, http.StatusUnauthorized},
		{"static without token", http.MethodGet, "/static/app.css", nil, http.StatusUnauthorized},
		{"api without token", http.MethodGet, "/api/stats", nil, http.StatusUnauthorized},
		{"api wrong token", http.MethodGet, "/api/stats", map[string]string{"Authorization": "Bearer nope"}, http.StatusUnauthorized},
		{"api bearer token", http.MethodGet, "/api/stats", map[string]string{"Authorization": "Bearer secret"}, http.StatusOK},
		{"api header token", http.MethodGet, "/api/stats", map[string]string{"X-API-Token": "secret"}, http.StatusOK},
		{"api query token rejected", http.MethodGet, "/api/stats?token=secret", nil, http.StatusUnauthorized},
		{"page POST without token", http.MethodPost, "/test", nil, http.StatusUnauthorized},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			for k, v := range tc.header {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestAuthMiddlewareBasicAuth(t *testing.T) {
	h := authMiddleware("secret", okHandler())
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.SetBasicAuth("any-user", "secret")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("basic auth status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if got := rec.Header().Values("WWW-Authenticate"); len(got) != 2 {
		t.Fatalf("WWW-Authenticate values = %v, want Bearer and Basic", got)
	}
}

func TestStartRefusesNonLoopbackWithoutToken(t *testing.T) {
	t.Setenv(TokenEnvVar, "")
	s := NewServer(ServerConfig{Host: "0.0.0.0", Port: 0, Paths: config.Paths{Root: t.TempDir()}})
	if err := s.Start(); err == nil {
		_ = s.Stop()
		t.Fatal("Start should refuse a non-loopback host without a token")
	}
}

func TestStartAllowsLoopbackWithoutToken(t *testing.T) {
	t.Setenv(TokenEnvVar, "")
	s := NewServer(ServerConfig{Host: "127.0.0.1", Port: 0, Paths: config.Paths{Root: t.TempDir()}})
	if err := s.Start(); err != nil {
		t.Fatalf("loopback without token should start for local development: %v", err)
	}
	defer func() { _ = s.Stop() }()

	// Port 0 is ephemeral: the OS picked a port and the server is actually
	// reachable there, independent of whatever else listens on this machine.
	port := s.Port()
	if port == 0 {
		t.Fatal("ephemeral port was not recorded after Start")
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://" + s.Addr() + "/api/health")
	if err != nil {
		t.Fatalf("health request to ephemeral port %d failed: %v", port, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d, want 200", resp.StatusCode)
	}
}

func TestStartRejectsInvalidPort(t *testing.T) {
	t.Setenv(TokenEnvVar, "")
	s := NewServer(ServerConfig{Host: "127.0.0.1", Port: 70000, Paths: config.Paths{Root: t.TempDir()}})
	if err := s.Start(); err == nil {
		_ = s.Stop()
		t.Fatal("Start should reject a port above 65535")
	}
}

func TestAuthMiddlewareDisabledWithoutToken(t *testing.T) {
	h := authMiddleware("", okHandler())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stats", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestRateLimiter(t *testing.T) {
	l := newRateLimiter(60, 2) // one token per second, burst 2
	now := time.Unix(0, 0)
	l.now = func() time.Time { return now }

	first, second := l.allow("a"), l.allow("a")
	if !first || !second {
		t.Fatal("burst requests should be allowed")
	}
	if l.allow("a") {
		t.Fatal("third request should be limited")
	}
	if !l.allow("b") {
		t.Fatal("other clients are independent")
	}
	now = now.Add(time.Second)
	if !l.allow("a") {
		t.Fatal("token should refill after one second")
	}
}

func TestLimitTestsOnlyAffectsTestEndpoints(t *testing.T) {
	l := newRateLimiter(1, 1)
	h := limitTests(l, okHandler())

	do := func(method, path string) int {
		req := httptest.NewRequest(method, path, nil)
		req.RemoteAddr = "192.0.2.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	if got := do(http.MethodPost, "/api/test"); got != http.StatusOK {
		t.Fatalf("first test = %d, want 200", got)
	}
	if got := do(http.MethodPost, "/api/test"); got != http.StatusTooManyRequests {
		t.Fatalf("second test = %d, want 429", got)
	}
	if got := do(http.MethodGet, "/api/stats"); got != http.StatusOK {
		t.Fatalf("stats = %d, want 200", got)
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	securityHeaders(okHandler()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff header")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("missing frame options header")
	}
}

func TestNewServerDefaults(t *testing.T) {
	t.Setenv(TokenEnvVar, "from-env")
	s := NewServer(ServerConfig{Paths: config.Paths{Root: t.TempDir()}})
	if s.host != "127.0.0.1" {
		t.Fatalf("default host = %q, want 127.0.0.1", s.host)
	}
	if s.port != 0 {
		t.Fatalf("omitted port = %d, want 0 (ephemeral; the CLI passes 8080 explicitly)", s.port)
	}
	if s.token != "from-env" {
		t.Fatalf("token = %q, want value from env", s.token)
	}
}

func TestStartReportsBusyPort(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port

	s := NewServer(ServerConfig{Host: "127.0.0.1", Port: port, Paths: config.Paths{Root: t.TempDir()}})
	if err := s.Start(); err == nil {
		_ = s.Stop()
		t.Fatal("Start should fail when the port is in use")
	}
}

func TestHealthEndpointThroughHandler(t *testing.T) {
	s := NewServer(ServerConfig{Token: "secret", Paths: config.Paths{Root: t.TempDir()}})
	h := s.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stats", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("stats without token = %d, want 401", rec.Code)
	}
}
