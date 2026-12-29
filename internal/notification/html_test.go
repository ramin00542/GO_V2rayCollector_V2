package notification

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTelegramHTMLIsEscapedPerValueAndMarkupStays(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]interface{}
		_ = json.Unmarshal(body, &payload)
		got, _ = payload["text"].(string)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	n, err := NewTelegramNotifier(map[string]string{
		"bot_token": "123:secret", "chat_id": "1", "api_base": server.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	err = n.Send(context.Background(), "آپدیت <b>غیرمجاز</b> & تمام", map[string]interface{}{
		"url":   `https://t.me/<script>alert(1)</script>&x`,
		"error": "a < b && c > d",
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	// Real markup from the notifier must survive...
	for _, tag := range []string{"<b>Details:</b>", "<b>url:</b>", "<code>", "</code>"} {
		if !strings.Contains(got, tag) {
			t.Fatalf("message lost its markup %q:\n%s", tag, got)
		}
	}
	// ...while every dynamic value is escaped and cannot inject tags.
	if strings.Contains(got, "<script>") || strings.Contains(got, "<b>غیرمجاز") || strings.Contains(got, "a < b && c > d") {
		t.Fatalf("unescaped dynamic value in message:\n%s", got)
	}
	for _, want := range []string{
		"&lt;b&gt;غیرمجاز&lt;/b&gt; &amp; تمام",
		"https://t.me/&lt;script&gt;alert(1)&lt;/script&gt;&amp;x",
		"a &lt; b &amp;&amp; c &gt; d",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("escaped value %q missing from message:\n%s", want, got)
		}
	}
	// Keys are emitted in a stable (sorted) order.
	if strings.Index(got, "<b>error:</b>") > strings.Index(got, "<b>url:</b>") {
		t.Fatalf("detail keys are not sorted:\n%s", got)
	}
}
