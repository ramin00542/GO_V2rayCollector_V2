package parser

import (
	"errors"
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// All hosts and tokens below are fake (example.com, 192.0.2.0/24).
const fakeToken = "FAKEtoken0123456789abcdefFAKE"

func TestHTTPProxyWithCredentialsIsAConfig(t *testing.T) {
	for _, raw := range []string{
		"http://user:pass@192.0.2.10:8080",
		"https://user:pass@proxy.example.com:443/",
		"https://user:pass@proxy.example.com:443?sni=proxy.example.com#display",
		"http://user:pass@192.0.2.10:3128?remarks=x",
	} {
		parsed, err := Parse(raw, false)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if parsed.Protocol != domain.ProtocolHTTP && parsed.Protocol != domain.ProtocolHTTPS {
			t.Fatalf("%s: protocol %s", raw, parsed.Protocol)
		}
	}
}

func TestWebAndSubscriptionURLsAreNotConfigs(t *testing.T) {
	for _, raw := range []string{
		"https://example.com:8443/some/page.html",
		"https://panel.example.com:2096/sub/" + fakeToken,
		"http://192.0.2.10:8080",
		"https://192.0.2.10:443/",
		"http://user:pass@192.0.2.10:8080/path",
		"http://user:pass@192.0.2.10:8080?token=abc",
		"http://user@192.0.2.10:8080",
		"http://user:pass@192.0.2.10",
		"https://example.com/docs",
	} {
		if _, err := Parse(raw, false); !errors.Is(err, ErrNotConfig) {
			t.Fatalf("%s: err = %v, want ErrNotConfig", raw, err)
		}
	}
}

func TestExtractSkipsWebURLsWithoutRejectingThem(t *testing.T) {
	text := strings.Join([]string{
		"see https://example.com/page and https://panel.example.com:2096/sub/" + fakeToken,
		"bare http://192.0.2.10:8080 and with path http://user:pass@192.0.2.11:8080/x",
		"query http://user:pass@192.0.2.12:8080?token=abc",
		"proxy http://user:pass@192.0.2.13:8080",
		"tg https://t.me/proxy?server=192.0.2.14&port=443&secret=abcdef",
		"bad port vless://id@example.com:99999",
	}, "\n")
	configs, rejected, stats := ExtractWithStats(text, false)
	if stats.SkippedWeb != 5 {
		t.Fatalf("SkippedWeb = %d, want 5", stats.SkippedWeb)
	}
	if len(rejected) != 1 || !strings.HasPrefix(rejected[0].Value, "vless://") {
		t.Fatalf("only the bad vless link is a rejection, got %d", len(rejected))
	}
	for _, r := range rejected {
		if strings.Contains(r.Value, "example.com/page") || strings.Contains(r.Value, "/sub/") || r.Reason == ErrNotConfig.Error() {
			t.Fatal("a web URL was counted as a rejected candidate")
		}
	}
	protocols := map[domain.Protocol]int{}
	for _, c := range configs {
		protocols[c.Protocol]++
		if strings.Contains(c.Value, "/sub/") || strings.Contains(c.Value, "example.com/page") {
			t.Fatal("a web URL became a config")
		}
	}
	if protocols[domain.ProtocolHTTP] != 1 || protocols[domain.ProtocolMTProto] != 1 || len(configs) != 2 {
		t.Fatalf("unexpected configs: %v", protocols)
	}
	// The deep variant reports the same skips.
	_, deepRejected, deepStats := ExtractDeepWithStats(text, false)
	if deepStats.SkippedWeb != 5 || len(deepRejected) != 1 {
		t.Fatalf("deep: skipped=%d rejected=%d", deepStats.SkippedWeb, len(deepRejected))
	}
}

func TestTelegramProxyLinksUnchanged(t *testing.T) {
	mt, err := Parse("https://t.me/proxy?server=192.0.2.20&port=443&secret=abcdef", false)
	if err != nil || mt.Protocol != domain.ProtocolMTProto {
		t.Fatalf("t.me/proxy: %v %s", err, mt.Protocol)
	}
	socks, err := Parse("https://t.me/socks?server=192.0.2.21&port=1080", false)
	if err != nil || socks.Protocol != domain.ProtocolTelegramSOCKS {
		t.Fatalf("t.me/socks: %v %s", err, socks.Protocol)
	}
}
