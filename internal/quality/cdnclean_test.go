package quality

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/cdnscan"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// offlineCDN replaces every network access of the Cloudflare stage: the
// range list comes from a fake transport and every edge IP is a local TLS
// server, so tests never scan the real Cloudflare network.
func offlineCDN(t *testing.T, ranges string) (*cdnscan.Scanner, *http.Client) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(server.Close)
	target := server.Listener.Addr().String()
	scanner := &cdnscan.Scanner{
		TLSConfig: &tls.Config{InsecureSkipVerify: true}, // #nosec G402 -- local test server
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, target)
		},
	}
	client := &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) { return 200, ranges })}
	return scanner, client
}

// cdnProber accepts every config pointed at an address with the prefix.
type cdnProber struct{ prefix string }

func (p cdnProber) Probe(ctx context.Context, value string, info linkinfo.Info) Outcome {
	if strings.HasPrefix(info.Server, p.prefix) {
		return Outcome{OK: true, Latency: 50 * time.Millisecond, Engine: "fake"}
	}
	return Outcome{Err: "dead", Engine: "fake"}
}

func rankedFor(t *testing.T, value, ip string) Ranked {
	t.Helper()
	info, err := linkinfo.Parse(value)
	if err != nil {
		t.Fatal(err)
	}
	return Ranked{Value: value, Info: info, Protocol: info.Protocol, IP: ip, Working: true}
}

func TestCDNBase(t *testing.T) {
	ranges := cdnscan.ParseRanges("104.16.0.0/13")
	cases := map[string]struct {
		value, ip string
		want      bool
	}{
		"vless ws tls":     {"vless://" + testUUID + "@cdn.example:443?security=tls&type=ws&sni=cdn.example", "104.16.0.5", true},
		"trojan grpc 2053": {"trojan://pw@cdn.example:2053?type=grpc&serviceName=g&sni=cdn.example", "104.17.0.5", true},
		"ip with host":     {"vless://" + testUUID + "@104.16.0.9:8443?security=tls&type=ws&host=cdn.example", "", true},
		"not cloudflare":   {"vless://" + testUUID + "@cdn.example:443?security=tls&type=ws&sni=cdn.example", "8.8.8.8", false},
		"tcp transport":    {"vless://" + testUUID + "@cdn.example:443?security=tls&sni=cdn.example", "104.16.0.5", false},
		"reality":          {"vless://" + testUUID + "@cdn.example:443?security=reality&type=ws&sni=cdn.example&pbk=K", "104.16.0.5", false},
		"plain http port":  {"vless://" + testUUID + "@cdn.example:80?security=tls&type=ws&sni=cdn.example", "104.16.0.5", false},
		"bare ip, no host": {"vless://" + testUUID + "@104.16.0.9:443?security=tls&type=ws", "", false},
		"shadowsocks":      {"ss://aes-256-gcm:pw@104.16.0.9:443#x", "", false},
	}
	for name, c := range cases {
		if got := CDNBase(rankedFor(t, c.value, c.ip), ranges); got != c.want {
			t.Errorf("%s: CDNBase = %v, want %v", name, got, c.want)
		}
	}
}

func TestRunCDNCleanWritesVariants(t *testing.T) {
	out := t.TempDir()
	scanner, client := offlineCDN(t, "104.16.0.0/24\n")
	settings := domain.QualitySettings{CDNClean: domain.CDNCleanSettings{SampleSize: 30, KeepTop: 4, VariantsPerConfig: 3, MaxBaseConfigs: 2}}.WithDefaults().CDNClean
	working := []Ranked{
		rankedFor(t, "vless://"+testUUID+"@a.example:443?security=tls&type=ws&sni=a.example#a", "104.16.0.10"),
		rankedFor(t, "vless://"+testUUID+"@a.example:443?security=tls&type=ws&sni=a.example&path=%2F2#a2", "104.16.0.10"), // same host: skipped
		rankedFor(t, "trojan://pw@1.2.3.4:443?sni=t.example#direct", "1.2.3.4"),                                           // not CDN
		rankedFor(t, "vless://"+testUUID+"@b.example:8443?security=tls&type=grpc&serviceName=g&sni=b.example#b", "104.16.0.20"),
		rankedFor(t, "vless://"+testUUID+"@c.example:443?security=tls&type=ws&sni=c.example#c", "104.16.0.30"), // over max_base_configs
	}
	stats, err := RunCDNClean(context.Background(), out, working, CDNOptions{
		Settings: settings, Prober: cdnProber{prefix: "104.16.0."}, Probers: 2,
		HTTPClient: client, Scanner: scanner, Rand: rand.New(rand.NewSource(7)), Now: time.Unix(1_700_000_000, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if stats.RangesNote != "" || stats.Sampled != 30 || stats.Clean != 4 || stats.Bases != 2 || stats.Variants != 6 || stats.Working != 6 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	ips := readLines(t, filepath.Join(out, "cdn_clean", "ips.txt"))
	if len(ips) != 4 {
		t.Fatalf("ips.txt: %v", ips)
	}
	configs := readLines(t, filepath.Join(out, "cdn_clean", "configs.txt"))
	if len(configs) != 6 {
		t.Fatalf("configs.txt: %v", configs)
	}
	for _, line := range configs {
		info, err := linkinfo.Parse(line)
		if err != nil {
			t.Fatal(err)
		}
		if !cdnscan.Contains(cdnscan.ParseRanges("104.16.0.0/24"), info.Server) || (info.SNI != "a.example" && info.SNI != "b.example") || !strings.Contains(info.Remark, "CF") {
			t.Fatalf("variant must use a clean IP and keep its SNI: %+v", info)
		}
	}
	var doc struct {
		IPs  []cdnscan.Result `json:"ips"`
		Note string           `json:"note"`
	}
	content, err := os.ReadFile(filepath.Join(out, "cdn_clean", "ips.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &doc); err != nil || len(doc.IPs) != 4 || !strings.Contains(doc.Note, "ISP") {
		t.Fatalf("ips.json: %s", content)
	}
}

func TestRunCDNCleanFallsBackToBuiltInRanges(t *testing.T) {
	scanner, _ := offlineCDN(t, "")
	failing := &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) { return 503, "" })}
	settings := domain.QualitySettings{CDNClean: domain.CDNCleanSettings{SampleSize: 5}}.WithDefaults().CDNClean
	stats, err := RunCDNClean(context.Background(), t.TempDir(), nil, CDNOptions{Settings: settings, HTTPClient: failing, Scanner: scanner, Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if stats.RangesNote == "" || stats.Sampled != 5 || stats.Clean != 5 || stats.Variants != 0 {
		t.Fatalf("unexpected stats %+v", stats)
	}
}
