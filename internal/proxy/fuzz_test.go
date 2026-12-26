package proxy

import "testing"

func FuzzNewDialer(f *testing.F) {
	for _, seed := range []string{
		"vless://11111111-1111-1111-1111-111111111111@example.com:443?security=tls&type=ws&path=/x",
		"vmess://eyJhZGQiOiJleGFtcGxlLmNvbSIsInBvcnQiOiI0NDMiLCJpZCI6IjExMTExMTExLTExMTEtMTExMS0xMTExLTExMTExMTExMTExMSJ9",
		"trojan://pass@example.com:443?sni=a",
		"ss://YWVzLTI1Ni1nY206cGFzcw@1.2.3.4:8388",
		"socks5://u:p@1.2.3.4:1080",
		"http://1.2.3.4:8080",
		"hysteria2://p@h:1",
		"vless://@:",
		"",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, link string) {
		dialer, err := NewDialer(link)
		if err == nil && dialer == nil {
			t.Fatalf("NewDialer(%q) returned neither dialer nor error", link)
		}
	})
}
