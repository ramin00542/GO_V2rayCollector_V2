package web

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// TokenEnvVar is the environment variable read when no token is configured
// explicitly. When a token is set, every route except /api/health requires
// it, pages included.
const TokenEnvVar = "V2C_WEB_TOKEN"

// isLoopbackHost reports whether host only accepts local connections.
func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// requestToken extracts a token from the Authorization header (Bearer or
// Basic, with the token as the password so browsers can prompt for it) or
// the X-API-Token header. Query-string tokens are deliberately not
// accepted: they leak into logs, history and referrers.
func requestToken(r *http.Request) string {
	if auth := r.Header.Get("Authorization"); auth != "" {
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			return strings.TrimSpace(auth[len("bearer "):])
		}
	}
	if _, password, ok := r.BasicAuth(); ok && password != "" {
		return password
	}
	return r.Header.Get("X-API-Token")
}

// needsAuth reports whether a request must carry the token. Everything is
// protected when a token is set, pages and reports included; only the
// health probe stays public so orchestrators can check liveness.
func needsAuth(r *http.Request) bool {
	return r.URL.Path != "/api/health"
}

// authMiddleware rejects requests without the expected token. An empty token
// disables authentication.
func authMiddleware(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	expected := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if needsAuth(r) {
			got := []byte(requestToken(r))
			if subtle.ConstantTimeCompare(got, expected) != 1 {
				w.Header().Add("WWW-Authenticate", `Bearer realm="v2collector"`)
				w.Header().Add("WWW-Authenticate", `Basic realm="v2collector", charset="UTF-8"`)
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// contentSecurityPolicy allows only same-origin scripts so an injected
// config or report can never run JavaScript. Styles come from our own
// stylesheet plus the Google Fonts stylesheet; fonts from gstatic.
const contentSecurityPolicy = "default-src 'self'; script-src 'self'; " +
	"style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; " +
	"img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; " +
	"form-action 'self'; frame-ancestors 'none'"

// securityHeaders adds conservative browser security headers.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		if requestIsHTTPS(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// rateLimiter is a small per-client token bucket.
type rateLimiter struct {
	mu      sync.Mutex
	rate    float64 // tokens per second
	burst   float64
	clients map[string]*bucket
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newRateLimiter(perMinute, burst int) *rateLimiter {
	return &rateLimiter{
		rate:    float64(perMinute) / 60.0,
		burst:   float64(burst),
		clients: make(map[string]*bucket),
		now:     time.Now,
	}
}

// allow reports whether key may make another request now.
func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b, ok := l.clients[key]
	if !ok {
		// Drop idle clients so the map cannot grow without bound.
		if len(l.clients) > 10000 {
			for k, v := range l.clients {
				if now.Sub(v.last) > 10*time.Minute {
					delete(l.clients, k)
				}
			}
		}
		b = &bucket{tokens: l.burst, last: now}
		l.clients[key] = b
	}

	b.tokens += now.Sub(b.last).Seconds() * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limitTests rate-limits the expensive config-test endpoints.
func limitTests(l *rateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expensive := r.Method == http.MethodPost && (r.URL.Path == "/api/test" || r.URL.Path == "/test")
		if expensive && !l.allow(clientKey(r)) {
			w.Header().Set("Retry-After", "60")
			writeError(w, http.StatusTooManyRequests, "too many test requests, try again later")
			return
		}
		next.ServeHTTP(w, r)
	})
}
