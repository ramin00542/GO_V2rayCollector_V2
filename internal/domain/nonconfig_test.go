package domain

import (
	"strings"
	"testing"
)

// Fake hosts and tokens only.
const fakeToken = "FAKEtoken0123456789abcdefFAKE"

func TestContainsSubscriptionToken(t *testing.T) {
	bad := []string{
		"https://panel.example.com:2096/sub/" + fakeToken,
		"http://192.0.2.5:8080/sub/" + fakeToken + "#name",
		"text before https://panel.example.com/sub/" + fakeToken + " after",
		"https://panel.example.com/sub/abcdEFGH12345678.ijklMNOP_qrstuvwx-yz",
		"vless://id@example.com:443?security=tls#https://panel.example.com/sub/" + fakeToken,
		"https://ramin00542.github.io/x/?u=https://panel.example.com/sub/" + fakeToken,
	}
	good := []string{
		"https://ramin00542.github.io/v2ray-configs/sub/best/best_200_base64.txt",
		"https://ramin00542.github.io/v2ray-configs/sub/working/chunks/sub1_base64.txt",
		"https://raw.githubusercontent.com/ramin00542/v2ray-configs/main/sub/" + fakeToken,
		"https://cdn.jsdelivr.net/gh/ramin00542/v2ray-configs@main/sub/" + fakeToken,
		"https://v2collector.ramin0057.workers.dev/sub/" + fakeToken,
		"https://example.com/sub/short",
		"https://example.com/sub/a_long_file_name_here_1234.txt",
		"https://example.com/sub/" + fakeToken + "/more",
		"https://example.com/subscription/" + fakeToken,
	}
	for _, value := range bad {
		if !ContainsSubscriptionToken(value) {
			t.Errorf("missed a token link (case %d)", len(value))
		}
		if redacted := RedactSubscriptionTokens(value); strings.Contains(redacted, fakeToken) || strings.Contains(redacted, "ijklMNOP") {
			t.Errorf("token survived redaction: %q", redacted)
		}
	}
	for _, value := range good {
		if ContainsSubscriptionToken(value) {
			t.Errorf("false positive: %q", value)
		}
		if RedactSubscriptionTokens(value) != value {
			t.Errorf("redaction changed an allowed link: %q", value)
		}
	}
}

func TestRedactSourceURL(t *testing.T) {
	source := "https://panel.example.com:2096/sub/" + fakeToken
	id := SourceID(source)
	for _, message := range []string{
		"GET " + source + ": HTTP 404",
		`Get "` + source + `": dial tcp 192.0.2.1:2096: i/o timeout`,
	} {
		got := RedactSourceURL(message, source)
		if strings.Contains(got, fakeToken) || strings.Contains(got, "panel.example.com") || !strings.Contains(got, id) {
			t.Fatalf("not redacted: %q", got)
		}
	}
	// Another token link in the same message is redacted too.
	other := "https://other.example.com/sub/" + fakeToken + "XYZ"
	if got := RedactSourceURL("redirect to "+other, source); strings.Contains(got, fakeToken) || !strings.Contains(got, RedactedURL) {
		t.Fatalf("other token link not redacted: %q", got)
	}
	if got := RedactSourceURL("plain error", ""); got != "plain error" {
		t.Fatalf("message changed: %q", got)
	}
}

func TestIsNonConfigValue(t *testing.T) {
	nonConfigs := []string{
		"https://example.com:8443/page",
		"http://192.0.2.1:8080",
		"https://panel.example.com:2096/sub/" + fakeToken,
		"trojan://pw@example.com:443#https://panel.example.com/sub/" + fakeToken,
	}
	configs := []string{
		"http://user:pass@192.0.2.1:8080",
		"https://user:pass@proxy.example.com:443?sni=proxy.example.com",
		"https://t.me/proxy?server=192.0.2.2&port=443&secret=ab",
		"https://t.me/socks?server=192.0.2.2&port=1080",
		"vless://id@example.com:443?security=tls",
	}
	for _, value := range nonConfigs {
		if !IsNonConfigValue(value) {
			t.Errorf("should be dropped: %q", value)
		}
	}
	for _, value := range configs {
		if IsNonConfigValue(value) {
			t.Errorf("should be kept: %q", value)
		}
	}
}
