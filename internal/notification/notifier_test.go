package notification

import (
	"context"
	"strings"
	"testing"
)

func TestTelegramErrorsNeverContainTheToken(t *testing.T) {
	const token = "123456:SECRET-token"
	// An unroutable base makes the request fail with a *url.Error that
	// quotes the full request URL.
	notifier, err := NewTelegramNotifier(map[string]string{"bot_token": token, "chat_id": "1", "api_base": "http://127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}
	err = notifier.Send(context.Background(), "hi", nil)
	if err == nil {
		t.Fatal("expected a connection error")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("error leaks the bot token: %v", err)
	}
}
