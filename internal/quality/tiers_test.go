package quality

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/clientfmt"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

func ranked(key string, latency int, score float64, info linkinfo.Info) Ranked {
	return Ranked{Key: key, Value: key, Latency: latency, Score: score, Working: true, Info: info, Protocol: info.Protocol}
}

func TestFastTopThresholdsAndOrder(t *testing.T) {
	working := []Ranked{
		ranked("slow", 900, 0.99, linkinfo.Info{}),
		ranked("fast-flaky", 50, 0.40, linkinfo.Info{}), // fast once, unstable
		ranked("fast-b", 180, 0.90, linkinfo.Info{}),
		ranked("fast-a", 120, 0.80, linkinfo.Info{}),
		ranked("edge", FastMaxLatencyMs, FastMinScore, linkinfo.Info{}),
		ranked("unknown-latency", 0, 0.99, linkinfo.Info{}),
	}
	top, eligible := FastTop(working, 2)
	if eligible != 3 {
		t.Fatalf("eligible = %d, want 3", eligible)
	}
	if len(top) != 2 || top[0].Key != "fast-a" || top[1].Key != "fast-b" {
		t.Fatalf("top = %+v, want fast-a then fast-b", top)
	}
}

func TestSecureEligible(t *testing.T) {
	cases := []struct {
		name string
		info linkinfo.Info
		want bool
	}{
		{"reality with key and sni", linkinfo.Info{Protocol: domain.ProtocolVLESS, Security: "reality", PublicKey: "k", SNI: "www.microsoft.com"}, true},
		{"reality without key", linkinfo.Info{Protocol: domain.ProtocolVLESS, Security: "reality", SNI: "www.microsoft.com"}, false},
		{"reality insecure", linkinfo.Info{Protocol: domain.ProtocolVLESS, Security: "reality", PublicKey: "k", SNI: "www.microsoft.com", Insecure: true}, false},
		{"tls with domain sni", linkinfo.Info{Protocol: domain.ProtocolTrojan, Security: "tls", SNI: "example.com"}, true},
		{"tls to raw ip no sni", linkinfo.Info{Protocol: domain.ProtocolVLESS, Security: "tls", Server: "203.0.113.7"}, false},
		{"tls insecure", linkinfo.Info{Protocol: domain.ProtocolVLESS, Security: "tls", SNI: "example.com", Insecure: true}, false},
		{"bare shadowsocks aead", linkinfo.Info{Protocol: domain.ProtocolShadowsocks, Security: "none", Method: "aes-256-gcm"}, false},
		{"bare vmess", linkinfo.Info{Protocol: domain.ProtocolVMess, Security: "none", VMessCipher: "auto"}, false},
		{"hysteria2 verified", linkinfo.Info{Protocol: domain.ProtocolHysteria2, Server: "example.com", SNI: "example.com"}, true},
		{"hysteria2 insecure", linkinfo.Info{Protocol: domain.ProtocolHysteria2, Server: "example.com", Insecure: true}, false},
		{"tuic raw ip no sni", linkinfo.Info{Protocol: domain.ProtocolTUIC, Server: "203.0.113.7"}, false},
	}
	for _, tc := range cases {
		if got := SecureEligible(tc.info); got != tc.want {
			t.Errorf("%s: SecureEligible = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSecureTopOrderAndEligible(t *testing.T) {
	secure := linkinfo.Info{Protocol: domain.ProtocolVLESS, Security: "reality", PublicKey: "k", SNI: "www.microsoft.com"}
	working := []Ranked{
		ranked("bare", 50, 0.99, linkinfo.Info{Protocol: domain.ProtocolShadowsocks, Security: "none"}),
		ranked("secure-b", 300, 0.80, secure),
		ranked("secure-a", 200, 0.90, secure),
	}
	top, eligible := SecureTop(working, 200)
	if eligible != 2 || len(top) != 2 || top[0].Key != "secure-a" || top[1].Key != "secure-b" {
		t.Fatalf("top = %+v eligible = %d", top, eligible)
	}
}

func TestValidatedProfileDropsOnlyBroken(t *testing.T) {
	proxies := make([]clientfmt.Proxy, 0, 8)
	for i := 0; i < 8; i++ {
		proxies = append(proxies, clientfmt.Proxy{Name: fmt.Sprintf("p%d", i)})
	}
	render := func(items []clientfmt.Proxy) ([]byte, int) {
		names := make([]string, 0, len(items))
		for _, item := range items {
			names = append(names, item.Name)
		}
		return []byte(strings.Join(names, ",")), len(items)
	}
	// The fake client rejects any profile containing p3 or p6.
	check := func(content []byte, _ time.Duration) error {
		for _, broken := range []string{"p3", "p6"} {
			for _, name := range strings.Split(string(content), ",") {
				if name == broken {
					return fmt.Errorf("broken proxy %s", broken)
				}
			}
		}
		return nil
	}
	content, count, dropped := validatedProfile(proxies, render, check)
	if dropped != 2 || count != 6 {
		t.Fatalf("dropped = %d count = %d, want 2 and 6", dropped, count)
	}
	if strings.Contains(string(content), "p3") || strings.Contains(string(content), "p6") {
		t.Fatalf("broken proxy survived: %s", content)
	}
	// No checker: published as rendered, nothing dropped.
	if _, count, dropped := validatedProfile(proxies, render, nil); count != 8 || dropped != 0 {
		t.Fatalf("unvalidated: count = %d dropped = %d", count, dropped)
	}
	// Clean profile: one check, nothing dropped.
	clean := func(content []byte, _ time.Duration) error { return nil }
	if _, count, dropped := validatedProfile(proxies, render, clean); count != 8 || dropped != 0 {
		t.Fatalf("clean: count = %d dropped = %d", count, dropped)
	}
}

func TestWriteOutputsLightPackAndIndex(t *testing.T) {
	dir := t.TempDir()
	var all []Ranked
	for i := 0; i < 30; i++ {
		all = append(all, Ranked{
			Key:     string(rune('a'+i%26)) + string(rune('0'+i/26)),
			Value:   "ss://YWVzLTI1Ni1nY206cGFzcw@192.0.2." + string(rune('1'+i%9)) + ":8388#x",
			Working: true, Score: float64(30 - i), Latency: 50 + i, Country: "US",
		})
	}
	stats, err := WriteOutputs(dir, all, domain.QualitySettings{}, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Light == 0 || stats.Light > 20 {
		t.Fatalf("light = %d, want 1..20", stats.Light)
	}
	for _, name := range []string{"best/light.txt", "best/light_base64.txt", "index.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index map[string]any
	if err := json.Unmarshal(raw, &index); err != nil {
		t.Fatal(err)
	}
	if index["working_configs"] == nil || index["tiers"] == nil {
		t.Fatalf("index missing counters: %s", raw)
	}
}
