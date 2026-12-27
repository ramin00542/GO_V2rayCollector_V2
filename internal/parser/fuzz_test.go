package parser

import "testing"

func FuzzExtractDeep(f *testing.F) {
	for _, seed := range []string{
		"vless://id@example.com:443?security=tls#a vmess://eyJhZGQiOiJ4IiwicG9ydCI6IjEiLCJpZCI6InkifQ==",
		"<div>ss://YWVzLTI1Ni1nY206cGFzcw@1.2.3.4:8388</div>",
		"dmxlc3M6Ly9pZEBleGFtcGxlLmNvbTo0NDM/c2VjdXJpdHk9dGxzCg==",
		"hysteria2://p@h:1 tuic://u:p@h:2 trojan://p@h:3",
		"tg://proxy?server=x&port=443&secret=ee",
		"",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		configs, _ := ExtractDeep(text, true)
		for _, config := range configs {
			if config.Fingerprint == "" {
				t.Fatalf("config without fingerprint from %q", text)
			}
		}
		_, _ = Extract(text, false)
		_, _ = DecodeBase64Text(text)
	})
}
