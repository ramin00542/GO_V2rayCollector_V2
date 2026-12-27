package linkinfo

import "testing"

// fuzzSeeds are realistic and malformed share links for every protocol the
// collector parses. They run as ordinary tests; `go test -fuzz` explores
// from them.
var fuzzSeeds = []string{
	"vless://11111111-1111-1111-1111-111111111111@example.com:443?security=reality&sni=a.com&pbk=key&sid=ab&type=grpc&serviceName=x#name",
	"vless://id@[2001:db8::1]:8443?type=ws&path=%2Fws&host=h.com&security=tls",
	"vmess://eyJhZGQiOiJleGFtcGxlLmNvbSIsInBvcnQiOiI0NDMiLCJpZCI6ImlkIiwibmV0Ijoid3MiLCJ0bHMiOiJ0bHMifQ==",
	"vmess://eyJhZGQiOjEsInBvcnQiOnt9LCJpZCI6W119",
	"vmess://%%%",
	"trojan://pass@example.com:443?security=tls&type=ws&path=/a#t",
	"trojan://@:0",
	"ss://YWVzLTI1Ni1nY206cGFzcw@1.2.3.4:8388#ss",
	"ss://YWVzLTI1Ni1nY206cGFzc0AxLjIuMy40Ojg4ODg=",
	"ss://method:pass@[::1]:1?plugin=obfs-local",
	"ss://@",
	"hysteria2://pass@example.com:443?obfs=salamander&obfs-password=x&sni=s.com&insecure=1",
	"hy2://user:pw@example.com",
	"tuic://uuid:pass@example.com:443?congestion_control=bbr&alpn=h3",
	"tuic://:@x:99999",
	"vless://",
	"://",
	"",
}

func FuzzParse(f *testing.F) {
	for _, seed := range fuzzSeeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		info, err := Parse(raw)
		if err != nil {
			return
		}
		if info.Server == "" {
			t.Fatalf("Parse(%q) accepted a link without a server", raw)
		}
		if info.Port < 1 || info.Port > 65535 {
			t.Fatalf("Parse(%q) port = %d", raw, info.Port)
		}
		_ = info.IdentityKey()
		_ = info.HostIsIP()
		renamed, err := Rename(raw, "🇩🇪 DE | vless | 42ms")
		if err != nil {
			return
		}
		// A renamed link must still parse to the same identity.
		again, err := Parse(renamed)
		if err != nil {
			t.Fatalf("renamed link %q no longer parses: %v (from %q)", renamed, err, raw)
		}
		if again.IdentityKey() != info.IdentityKey() {
			t.Fatalf("rename changed identity:\n%q\n%q", info.IdentityKey(), again.IdentityKey())
		}
	})
}

func FuzzDecodeBase64(f *testing.F) {
	for _, seed := range []string{"YWJj", "YWJj==", "YW Jj", "%3D%3D", "-_-_", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		_, _ = DecodeBase64(value)
	})
}
