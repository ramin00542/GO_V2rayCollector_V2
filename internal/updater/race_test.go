package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/notification"
)

type recordingNotifier struct {
	mu    sync.Mutex
	sent  []map[string]interface{}
	delay time.Duration
}

func (r *recordingNotifier) Send(_ context.Context, _ string, details map[string]interface{}) error {
	time.Sleep(r.delay)
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := make(map[string]interface{}, len(details))
	for k, v := range details {
		copied[k] = v
	}
	r.sent = append(r.sent, copied)
	return nil
}

func (r *recordingNotifier) Close() error { return nil }

func (r *recordingNotifier) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.sent)
}

func (r *recordingNotifier) all() []map[string]interface{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]map[string]interface{}, len(r.sent))
	copy(out, r.sent)
	return out
}

// TestUpdatePersistsLastConfigsAndNotifiesDelta pins the baseline count and
// the "change" value sent to notifiers. The old code updated LastConfigs on
// a local copy after storing the state, so the baseline never advanced and
// the notification closure read the variable the function was still writing.
func TestUpdatePersistsLastConfigsAndNotifiesDelta(t *testing.T) {
	cs := &contentServer{}
	server := httptest.NewServer(cs)
	defer server.Close()

	rec := &recordingNotifier{delay: 5 * time.Millisecond}
	u := newTestUpdater(t)
	u.notifier = notification.NewMultiNotifier(rec)
	u.config.NotifyOnUpdate = true
	sub := domain.Source{URL: server.URL + "/sub", Enabled: true}
	ctx := context.Background()

	cs.set(http.StatusOK, "vless://id@example.com:443?security=tls#one\ntrojan://pw@b.example.com:443#two\n")
	if err := u.updateSubscription(ctx, sub); err != nil {
		t.Fatalf("first update: %v", err)
	}
	state, _ := u.GetState(sub.URL)
	if state.CurrentConfigs != 2 || state.LastConfigs != 2 {
		t.Fatalf("after first update: CurrentConfigs=%d LastConfigs=%d, want 2/2", state.CurrentConfigs, state.LastConfigs)
	}

	cs.set(http.StatusOK, "vless://id@example.com:443?security=tls#one\ntrojan://pw@b.example.com:443#two\nss://aes-256-gcm:pw@1.2.3.4:8388#three\n")
	if err := u.updateSubscription(ctx, sub); err != nil {
		t.Fatalf("second update: %v", err)
	}
	state, _ = u.GetState(sub.URL)
	if state.CurrentConfigs != 3 || state.LastConfigs != 3 {
		t.Fatalf("after second update: CurrentConfigs=%d LastConfigs=%d, want 3/3 (baseline must advance)", state.CurrentConfigs, state.LastConfigs)
	}

	// Notifications are sent from their own goroutines, so they may arrive in
	// any order. Wait for the second update's notification by content instead
	// of assuming the last recorded one is the newest.
	deadline := time.Now().Add(2 * time.Second)
	var second map[string]interface{}
	for time.Now().Before(deadline) {
		for _, sent := range rec.all() {
			if sent["new_configs"] == 3 {
				second = sent
				break
			}
		}
		if second != nil && rec.count() >= 2 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if second == nil {
		t.Fatalf("no notification with new_configs=3 among %v", rec.all())
	}
	if second["change"] != 1 {
		t.Fatalf("second update notification = %v, want change=1", second)
	}
	if rec.count() != 2 {
		t.Fatalf("recorded %d notifications, want 2", rec.count())
	}

	// The saved state file must carry the advanced baseline too.
	if err := u.saveState(); err != nil {
		t.Fatalf("saveState: %v", err)
	}
	reloaded := newTestUpdater(t)
	reloaded.stateFile = u.stateFile
	if err := reloaded.loadState(); err != nil {
		t.Fatalf("loadState: %v", err)
	}
	if got, ok := reloaded.GetState(sub.URL); !ok || got.LastConfigs != 3 {
		t.Fatalf("persisted state = %+v (ok=%v), want LastConfigs=3", got, ok)
	}
}

// TestUpdaterConcurrentReadersAndWriters runs updates, state saves and all
// read APIs at once; with -race it guards the map locking of saveState and
// the notification closure.
func TestUpdaterConcurrentReadersAndWriters(t *testing.T) {
	cs := &contentServer{}
	server := httptest.NewServer(cs)
	defer server.Close()
	cs.set(http.StatusOK, "vless://id@example.com:443?security=tls#one\n")

	rec := &recordingNotifier{delay: time.Millisecond}
	u := newTestUpdater(t)
	u.notifier = notification.NewMultiNotifier(rec)
	u.config.NotifyOnUpdate = true
	u.config.NotifyOnError = true

	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		sub := domain.Source{URL: server.URL + "/sub" + string(rune('a'+i)), Enabled: true}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				_ = u.updateSubscription(ctx, sub)
			}
		}()
	}
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_, _ = u.GetState(server.URL + "/suba")
				_ = u.GetAllStates()
				_ = u.GetUpdatedSubscriptions()
				u.ResetUpdatedFlags()
				_ = u.saveState()
			}
		}()
	}
	wg.Wait()
}
