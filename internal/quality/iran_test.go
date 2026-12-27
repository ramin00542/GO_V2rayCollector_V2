package quality

import (
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

func TestIranScoreCategories(t *testing.T) {
	cases := []struct {
		name string
		info linkinfo.Info
		min  int
		max  int
	}{
		{"reality known sni 443", linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "203.0.113.1", Port: 443, Network: "tcp", Security: "reality", SNI: "www.microsoft.com"}, 85, 100},
		{"reality unknown sni", linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "example.net", Port: 443, Network: "tcp", Security: "reality", SNI: "random-site.example"}, 60, 84},
		{"cdn shaped ws tls domain 443", linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "cdn.example.com", Port: 443, Network: "ws", Security: "tls", SNI: "cdn.example.com"}, 70, 100},
		{"plain tls raw ip", linkinfo.Info{Protocol: domain.ProtocolTrojan, Server: "203.0.113.2", Port: 443, Network: "tcp", Security: "tls", SNI: "203.0.113.2"}, 0, 59},
		{"bare shadowsocks high port", linkinfo.Info{Protocol: domain.ProtocolShadowsocks, Server: "203.0.113.3", Port: 19999, Network: "tcp"}, 0, 30},
		{"insecure penalized", linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "cdn.example.com", Port: 443, Network: "ws", Security: "tls", SNI: "cdn.example.com", Insecure: true}, 0, 69},
		{"hysteria2 quic", linkinfo.Info{Protocol: domain.ProtocolHysteria2, Server: "example.com", Port: 443, Network: "tcp"}, 0, 59},
	}
	for _, tc := range cases {
		got := IranScore(tc.info)
		if got < tc.min || got > tc.max {
			t.Errorf("%s: IranScore = %d, want %d..%d", tc.name, got, tc.min, tc.max)
		}
	}
}

func TestIranTopFiltersAndOrders(t *testing.T) {
	working := []Ranked{
		{Key: "ss", Score: 0.99, Info: linkinfo.Info{Protocol: domain.ProtocolShadowsocks, Server: "203.0.113.3", Port: 19999}},
		{Key: "cdn", Score: 0.9, Info: linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "cdn.example.com", Port: 443, Network: "ws", Security: "tls", SNI: "cdn.example.com"}},
		{Key: "reality", Score: 0.5, Info: linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "203.0.113.1", Port: 443, Network: "tcp", Security: "reality", SNI: "www.microsoft.com"}},
	}
	top, total := IranTop(working, 200)
	if total != 2 || len(top) != 2 {
		t.Fatalf("IranTop total=%d len=%d, want 2/2", total, len(top))
	}
	if top[0].Key != "reality" || top[1].Key != "cdn" {
		t.Fatalf("order = %s,%s want reality,cdn", top[0].Key, top[1].Key)
	}
	limited, _ := IranTop(working, 1)
	if len(limited) != 1 {
		t.Fatalf("limited len=%d want 1", len(limited))
	}
}
