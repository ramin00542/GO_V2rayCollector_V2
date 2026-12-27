package parser

import (
	"encoding/base64"
	"strings"
	"testing"
)

const deepUUID = "11111111-2222-3333-4444-555555555555"

func TestExtractDeep(t *testing.T) {
	inline := "vless://" + deepUUID + "@a.example.com:443?security=tls&sni=a.example.com#inline"
	coded := "trojan://secret@b.example.com:443?sni=b.example.com#coded"
	blobLinks := "vless://" + deepUUID + "@c.example.com:443?security=tls&sni=c.example.com#blob\nss://YWVzLTI1Ni1nY206cGFzcw@d.example.com:8388#ss"
	blob := base64.StdEncoding.EncodeToString([]byte(blobLinks))
	page := `<div class="tgme_widget_message_text">` + inline + `<br/>` +
		`<code>` + strings.Replace(coded, "@", "&#64;", 1) + `</code><br/>` +
		`<pre>` + blob[:40] + `<br/>` + blob[40:] + `</pre>` +
		`Copy this: ` + blob + `</div>`
	configs, _ := ExtractDeep(page, false)
	if len(configs) != 4 {
		values := []string{}
		for _, c := range configs {
			values = append(values, c.Value)
		}
		t.Fatalf("expected 4 configs, got %d: %v", len(configs), values)
	}
	wrapped := ""
	for i := 0; i < len(blob); i += 20 {
		end := i + 20
		if end > len(blob) {
			end = len(blob)
		}
		wrapped += blob[i:end] + "\n"
	}
	if configs, _ := ExtractDeep(wrapped, false); len(configs) != 2 {
		t.Fatalf("line-wrapped base64 subscription: got %d", len(configs))
	}
	if configs, _ := ExtractDeep("hello "+strings.Repeat("A", 80), false); len(configs) != 0 {
		t.Fatal("random blobs must not create configs")
	}
}
