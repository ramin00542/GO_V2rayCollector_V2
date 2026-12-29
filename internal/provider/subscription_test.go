package provider

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/mtproxy"
)

func TestSubscriptionUsesBase64OnlyAsFallback(t *testing.T) {
	content := base64.StdEncoding.EncodeToString([]byte("vless://id@example.com:443?security=tls"))
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write([]byte(content))
	}))
	defer server.Close()
	client, err := fetch.NewClient(fetch.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	provider := NewSubscriptionProvider(client, nil, false)
	result := provider.Fetch(context.Background(), domain.Source{URL: server.URL, Enabled: true, Kind: domain.SourceSubscription})
	if result.Error != "" || result.Accepted != 1 || result.Configs[0].Protocol != domain.ProtocolVLESS {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestSummary(t *testing.T) {
	summary := Summarize([]domain.ProviderResult{{Accepted: 2}, {Error: "network", Rejected: 1}})
	if summary.Requests != 2 || summary.Succeeded != 1 || summary.Failed != 1 || summary.Accepted != 2 || summary.Rejected != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
}

// F-102: MTProto proxies found in a subscription must be labelled with the
// source's short ID, because the label is published in output/mtproto.
func TestSubscriptionMTProxySourceNeverCarriesTheURL(t *testing.T) {
	const token = "abcdefghijklmnopqrstuvwx"
	ee := "ee" + strings.Repeat("ab", 16) + hex.EncodeToString([]byte("www.google.com"))
	body := "connect: https://t.me/proxy?server=proxy.example.com&port=443&secret=" + ee
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write([]byte(body))
	}))
	defer server.Close()
	tokenURL := server.URL + "/sub/" + token

	client, err := fetch.NewClient(fetch.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	provider := NewSubscriptionProvider(client, nil, false)
	result := provider.Fetch(context.Background(), domain.Source{URL: tokenURL, Enabled: true, Kind: domain.SourceSubscription})
	if result.Error != "" || len(result.MTProxies) != 1 {
		t.Fatalf("unexpected result: error=%q proxies=%d", result.Error, len(result.MTProxies))
	}
	want := "source:" + domain.SourceID(tokenURL)
	if got := result.MTProxies[0].Source; got != want {
		t.Fatalf("proxy source = %q, want %q", got, want)
	}
	if strings.Contains(result.MTProxies[0].Source, token) || strings.Contains(result.MTProxies[0].Source, server.URL) {
		t.Fatalf("proxy source leaks the subscription URL: %q", result.MTProxies[0].Source)
	}

	// The same label is what lands in the published proxies.json.
	dir := filepath.Join(t.TempDir(), "mtproto")
	tested := []mtproxy.Tested{{MTProxy: result.MTProxies[0], Link: "https://t.me/proxy?server=proxy.example.com&port=443&secret=" + ee, LatencyMs: 120}}
	if err := mtproxy.WriteOutput(dir, tested, time.Now().UTC()); err != nil {
		t.Fatalf("WriteOutput: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "proxies.json"))
	if err != nil {
		t.Fatalf("read proxies.json: %v", err)
	}
	if strings.Contains(string(raw), token) || strings.Contains(string(raw), "/sub/") {
		t.Fatalf("proxies.json leaks the subscription URL: %s", raw)
	}
	var doc struct {
		Proxies []struct {
			Source string `json:"source"`
		} `json:"proxies"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || len(doc.Proxies) != 1 || doc.Proxies[0].Source != want {
		t.Fatalf("unexpected proxies.json: %s (%v)", raw, err)
	}
}
