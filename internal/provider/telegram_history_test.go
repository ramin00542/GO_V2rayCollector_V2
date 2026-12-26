package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
)

func previewPage(firstID int, at time.Time, config string) string {
	return fmt.Sprintf(`<div data-post="chan/%d"><time datetime="%s"></time>%s</div><div data-post="chan/%d"><time datetime="%s"></time></div>`,
		firstID, at.Format(time.RFC3339), config, firstID+1, at.Add(time.Minute).Format(time.RFC3339))
}

func TestTelegramReadsOlderPagesWithinAge(t *testing.T) {
	now := time.Now().UTC()
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		switch r.URL.Query().Get("before") {
		case "":
			fmt.Fprint(w, previewPage(100, now.Add(-time.Hour), "trojan://a@one.example.com:443"))
		case "100":
			fmt.Fprint(w, previewPage(80, now.Add(-30*time.Hour), "trojan://b@two.example.com:443"))
		default:
			t.Errorf("page older than the age cap must not be requested: %s", r.URL)
		}
	}))
	defer server.Close()
	client, err := fetch.NewClient(fetch.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	provider := NewTelegramProvider(client, nil, false)
	provider.publicBaseURL = server.URL
	provider.SetHistory(3, 24*time.Hour)
	result := provider.Fetch(context.Background(), domain.Channel{Name: "chan", URL: "https://t.me/s/chan", Enabled: true})
	if result.Error != "" || result.Accepted != 2 || requests != 2 {
		t.Fatalf("expected 2 configs from 2 pages, got %+v (requests %d)", result, requests)
	}

	requests = 0
	provider.SetHistory(0, 24*time.Hour)
	result = provider.Fetch(context.Background(), domain.Channel{Name: "chan", URL: "https://t.me/s/chan", Enabled: true})
	if result.Accepted != 1 || requests != 1 {
		t.Fatalf("history disabled must read one page, got %d configs / %d requests", result.Accepted, requests)
	}
}

func TestOldestPost(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	id, oldest := oldestPost(previewPage(7, at, ""))
	if id != 7 || !oldest.Equal(at) {
		t.Fatalf("unexpected oldest post %d %v", id, oldest)
	}
}
