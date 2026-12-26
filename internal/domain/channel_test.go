package domain

import "testing"

func TestNormalizeChannelName(t *testing.T) {
	cases := map[string]string{
		"https://t.me/s/V2ray_Alpha":  "v2ray_alpha",
		"https://t.me/s/v2ray_alpha/": "v2ray_alpha",
		"http://telegram.me/Name":     "name",
		"@Name":                       "name",
		"plain":                       "plain",
		"https://t.me/s/a/../../b":    "",
		"../etc":                      "",
		"https://t.me/x?y=1":          "",
		"":                            "",
		"https://evil.com/s/x":        "",
	}
	for input, want := range cases {
		if got := NormalizeChannelName(input); got != want {
			t.Errorf("NormalizeChannelName(%q) = %q; want %q", input, got, want)
		}
	}
}
