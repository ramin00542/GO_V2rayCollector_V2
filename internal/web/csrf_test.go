package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// csrfCookieFrom performs a GET through the middleware and returns the
// issued CSRF token and cookie.
func csrfCookieFrom(t *testing.T, h http.Handler) (string, *http.Cookie) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	for _, c := range rec.Result().Cookies() {
		if c.Name == csrfCookieName {
			if !validCSRFCookie(c.Value) {
				t.Fatalf("issued CSRF cookie has unexpected value %q", c.Value)
			}
			return c.Value, c
		}
	}
	t.Fatal("GET did not issue a CSRF cookie")
	return "", nil
}

func TestCSRFProtectionRejectsUnsafeRequestsWithoutToken(t *testing.T) {
	h := csrfProtection(okHandler())
	token, cookie := csrfCookieFrom(t, h)

	newPost := func(path, contentType, body string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.AddCookie(cookie)
		return req
	}

	cases := []struct {
		name string
		req  *http.Request
		want int
	}{
		{"cookie but no header", newPost("/api/test", "application/json", `{"config":"x"}`), http.StatusForbidden},
		{"correct header and cookie", func() *http.Request {
			req := newPost("/api/test", "application/json", `{"config":"x"}`)
			req.Header.Set(csrfHeaderName, token)
			return req
		}(), http.StatusOK},
		{"wrong header", func() *http.Request {
			req := newPost("/api/test", "application/json", `{"config":"x"}`)
			req.Header.Set(csrfHeaderName, "not-the-token")
			return req
		}(), http.StatusForbidden},
		{"header without cookie", func() *http.Request {
			req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(csrfHeaderName, token)
			return req
		}(), http.StatusForbidden},
		{"cross-site origin", func() *http.Request {
			req := newPost("/api/test", "application/json", `{}`)
			req.Header.Set(csrfHeaderName, token)
			req.Header.Set("Origin", "https://evil.example")
			return req
		}(), http.StatusForbidden},
		{"cross-site fetch metadata", func() *http.Request {
			req := newPost("/api/test", "application/json", `{}`)
			req.Header.Set(csrfHeaderName, token)
			req.Header.Set("Sec-Fetch-Site", "cross-site")
			return req
		}(), http.StatusForbidden},
		{"same-origin browser request", func() *http.Request {
			req := newPost("/api/test", "application/json", `{}`)
			req.Header.Set(csrfHeaderName, token)
			req.Header.Set("Origin", "http://example.com")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
			return req
		}(), http.StatusOK},
		{"form field token", newPost("/test", "application/x-www-form-urlencoded", url.Values{"csrf_token": {token}, "config": {"vless://x"}}.Encode()), http.StatusOK},
		{"form without token", newPost("/test", "application/x-www-form-urlencoded", "config=x"), http.StatusForbidden},
		{"bearer header is exempt", func() *http.Request {
			req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{}`))
			req.Header.Set("Authorization", "Bearer secret")
			return req
		}(), http.StatusOK},
		{"api token header is exempt", func() *http.Request {
			req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{}`))
			req.Header.Set("X-API-Token", "secret")
			return req
		}(), http.StatusOK},
		{"basic auth is not exempt", func() *http.Request {
			req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{}`))
			req.SetBasicAuth("user", "secret")
			return req
		}(), http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tc.req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestCSRFProtectionPreservesFormBodyForHandlers(t *testing.T) {
	var handlerBody string
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		handlerBody = string(body)
		w.WriteHeader(http.StatusOK)
	})
	h := csrfProtection(echo)
	token, cookie := csrfCookieFrom(t, h)

	form := url.Values{"csrf_token": {token}, "config": {"vless://example"}}.Encode()
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if handlerBody != form {
		t.Fatalf("handler body = %q, want %q", handlerBody, form)
	}
}

func TestCSRFCookieAttributes(t *testing.T) {
	h := csrfProtection(okHandler())

	_, plain := csrfCookieFrom(t, h)
	if plain.SameSite != http.SameSiteStrictMode {
		t.Fatalf("SameSite = %v, want Strict", plain.SameSite)
	}
	if plain.Secure {
		t.Fatal("cookie over plain HTTP must not be Secure")
	}
	if plain.HttpOnly {
		t.Fatal("CSRF cookie must be readable by the dashboard script")
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.com/test", nil))
	for _, c := range rec.Result().Cookies() {
		if c.Name == csrfCookieName && !c.Secure {
			t.Fatal("cookie issued over HTTPS must be Secure")
		}
	}
}

func TestSecurityHeadersCSPAndHSTS(t *testing.T) {
	h := securityHeaders(okHandler())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	if csp == "" {
		t.Fatal("missing Content-Security-Policy header")
	}
	for _, want := range []string{"script-src 'self'", "frame-ancestors 'none'", "object-src 'none'", "base-uri 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP %q missing %q", csp, want)
		}
	}
	if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
		t.Errorf("CSP allows unsafe inline/eval: %q", csp)
	}
	if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS sent over plain HTTP: %q", got)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.com/", nil))
	if got := rec.Header().Get("Strict-Transport-Security"); !strings.Contains(got, "max-age=") {
		t.Errorf("HSTS over HTTPS = %q, want max-age", got)
	}
}

// TestPagesHaveNoInlineScriptOrHandlers guards the CSP: the templates must
// not contain inline scripts, inline event handlers or style attributes,
// otherwise tightening script-src/style-src would break the pages.
func TestPagesHaveNoInlineScriptOrHandlers(t *testing.T) {
	templates := []string{"index.html", "dashboard.html", "configs.html", "reports.html", "test.html"}
	for _, name := range templates {
		content, err := readRepoTemplate(name)
		if err != nil {
			t.Fatalf("read template %s: %v", name, err)
		}
		lower := strings.ToLower(content)
		if strings.Contains(lower, "<script>") {
			t.Errorf("%s still has an inline <script> block", name)
		}
		for _, attr := range []string{" onclick=", " onchange=", " onload=", " onerror=", " oninput=", " onsubmit=", " style="} {
			if strings.Contains(lower, attr) {
				t.Errorf("%s still has inline attribute %q", name, strings.TrimSpace(attr))
			}
		}
		if !strings.Contains(content, `<script src="/static/js/app.js"></script>`) {
			t.Errorf("%s does not load app.js", name)
		}
	}
	if content, err := readRepoTemplate("test.html"); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(content, `name="csrf_token"`) {
		t.Error("test.html is missing the hidden csrf_token field")
	}
}

// TestCSRFThroughServerHandler checks the full middleware chain with HTTP
// Basic auth (what the browser dashboard uses): the cross-site-style POST
// is refused, and the same POST with the cookie + header passes the CSRF
// layer.
func TestCSRFThroughServerHandler(t *testing.T) {
	t.Setenv(TokenEnvVar, "")
	s := NewServer(ServerConfig{Token: "secret", Paths: Paths{Root: t.TempDir()}})
	h := s.Handler()

	post := func(csrf string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{"config":"vless://x"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth("user", "secret")
		if csrf != "" {
			req.Header.Set(csrfHeaderName, csrf)
			req.AddCookie(&http.Cookie{Name: csrfCookieName, Value: csrf})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if got := post(""); got != http.StatusForbidden {
		t.Fatalf("POST without CSRF token = %d, want 403", got)
	}
	token, _ := newCSRFToken()
	if got := post(token); got == http.StatusForbidden || got == http.StatusUnauthorized {
		t.Fatalf("POST with valid CSRF token = %d, want it to pass the CSRF layer", got)
	}
}
