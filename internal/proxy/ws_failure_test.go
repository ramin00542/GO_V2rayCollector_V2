package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A refused WebSocket upgrade must return an error, not panic (the dialers
// used to close the nil connection returned by wsHandshake).
func TestWebSocketUpgradeFailureDoesNotPanic(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no upgrade", http.StatusBadRequest)
	}))
	defer server.Close()
	address := strings.TrimPrefix(server.URL, "http://")
	links := []string{
		"vless://11111111-2222-3333-4444-555555555555@" + address + "?type=ws&path=/x&security=none#v",
		"trojan://pw@" + address + "?type=ws&path=/x&security=none#t",
	}
	for _, link := range links {
		dialer, err := NewDialer(link)
		if err != nil {
			t.Logf("%s: %v (skipped)", link, err)
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		conn, err := dialer.DialContext(ctx, "tcp", "example.com:80")
		cancel()
		if err == nil {
			conn.Close()
			t.Fatalf("%s: expected an upgrade error", link)
		}
	}
}
