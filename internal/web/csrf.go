package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	// csrfCookieName carries the random double-submit token. It is readable
	// by the dashboard JavaScript on purpose (it is not a credential; the
	// credential is the separate auth token).
	csrfCookieName = "v2c_csrf"
	// csrfHeaderName is the header the dashboard sends on state-changing
	// API requests.
	csrfHeaderName = "X-CSRF-Token"
	// csrfFormField is the hidden field HTML forms (the manual test form)
	// use when JavaScript is unavailable.
	csrfFormField = "csrf_token"
	// csrfTokenBytes is the entropy of a token (32 bytes -> 43 base64 chars).
	csrfTokenBytes = 32
	// maxCSRFFormBytes bounds how much of a form body the CSRF check reads.
	maxCSRFFormBytes = 1 << 20
)

type csrfContextKey struct{}

// csrfTokenFromRequest returns the CSRF token the middleware bound to the
// request. Handlers use it to embed the token in forms.
func csrfTokenFromRequest(r *http.Request) string {
	token, _ := r.Context().Value(csrfContextKey{}).(string)
	return token
}

func newCSRFToken() (string, error) {
	buf := make([]byte, csrfTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// validCSRFCookie reports whether value has the shape of a token we issue.
func validCSRFCookie(value string) bool {
	if len(value) != base64.RawURLEncoding.EncodedLen(csrfTokenBytes) {
		return false
	}
	for _, c := range value {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

// requestIsHTTPS reports whether the browser reached us over HTTPS, either
// directly or through a TLS-terminating proxy.
func requestIsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	}
	return false
}

// headerAuth reports whether the request authenticates with a header a
// browser never attaches on its own (Bearer token or X-API-Token). Such
// requests cannot be forged by a third-party page, so they are exempt from
// the CSRF check. HTTP Basic is deliberately NOT exempt: browsers replay
// cached Basic credentials on cross-site form posts.
func headerAuth(r *http.Request) bool {
	if r.Header.Get("X-API-Token") != "" {
		return true
	}
	return strings.HasPrefix(strings.ToLower(r.Header.Get("Authorization")), "bearer ")
}

// sameOriginRequest rejects state-changing requests a browser marks as
// cross-site. Non-browser clients send neither Origin nor Referer; for them
// the double-submit token check still applies.
func sameOriginRequest(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		scheme := "http"
		if requestIsHTTPS(r) {
			scheme = "https"
		}
		return strings.EqualFold(origin, scheme+"://"+r.Host)
	}
	if referer := r.Header.Get("Referer"); referer != "" {
		u, err := url.Parse(referer)
		return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
	}
	return true
}

// suppliedCSRFToken returns the token the request presents, from the header
// or, for urlencoded form posts, from the hidden form field. The body is
// restored afterwards so handlers can still read it.
func suppliedCSRFToken(r *http.Request) string {
	if token := r.Header.Get(csrfHeaderName); token != "" {
		return token
	}
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if !strings.HasPrefix(contentType, "application/x-www-form-urlencoded") {
		return ""
	}
	if r.Body == nil {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxCSRFFormBytes+1))
	if err != nil || len(body) > maxCSRFFormBytes {
		return ""
	}
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return ""
	}
	return values.Get(csrfFormField)
}

// csrfProtection issues the double-submit cookie when missing and requires
// state-changing requests to (1) come from the same origin and (2) echo the
// cookie value in the X-CSRF-Token header or the csrf_token form field.
func csrfProtection(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if cookie, err := r.Cookie(csrfCookieName); err == nil && validCSRFCookie(cookie.Value) {
			token = cookie.Value
		}
		if token == "" {
			fresh, err := newCSRFToken()
			if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to create CSRF token")
				return
			}
			token = fresh
			http.SetCookie(w, &http.Cookie{
				Name:     csrfCookieName,
				Value:    token,
				Path:     "/",
				MaxAge:   12 * 60 * 60,
				SameSite: http.SameSiteStrictMode,
				Secure:   requestIsHTTPS(r),
			})
		}
		r = r.WithContext(context.WithValue(r.Context(), csrfContextKey{}, token))

		if isSafeMethod(r.Method) || headerAuth(r) {
			next.ServeHTTP(w, r)
			return
		}
		supplied := suppliedCSRFToken(r)
		if !sameOriginRequest(r) || supplied == "" ||
			subtle.ConstantTimeCompare([]byte(supplied), []byte(token)) != 1 {
			writeError(w, http.StatusForbidden, "CSRF check failed: missing or invalid CSRF token")
			return
		}
		next.ServeHTTP(w, r)
	})
}
