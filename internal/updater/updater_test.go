package updater

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/logging"
)

func TestLoadUpdaterConfigMissingFileUsesDefaults(t *testing.T) {
	cfg, err := LoadUpdaterConfig(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("LoadUpdaterConfig: %v", err)
	}
	if cfg.CheckInterval != 24*time.Hour || cfg.MaxRetries != 3 || !cfg.NotifyOnUpdate || !cfg.NotifyOnError {
		t.Fatalf("defaults = %+v", cfg)
	}
}

func TestLoadUpdaterConfigReadsIntervalInHours(t *testing.T) {
	path := filepath.Join(t.TempDir(), "updater.json")
	body := `{"check_interval": 1.5, "max_retries": 7, "notify_on_update": false, "notify_on_error": true}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadUpdaterConfig(path)
	if err != nil {
		t.Fatalf("LoadUpdaterConfig: %v", err)
	}
	if cfg.CheckInterval != 90*time.Minute {
		t.Fatalf("CheckInterval = %v; want 1h30m", cfg.CheckInterval)
	}
	if cfg.MaxRetries != 7 || cfg.NotifyOnUpdate || !cfg.NotifyOnError {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestLoadUpdaterConfigZeroIntervalFallsBackToADay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "updater.json")
	if err := os.WriteFile(path, []byte(`{"max_retries": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadUpdaterConfig(path)
	if err != nil {
		t.Fatalf("LoadUpdaterConfig: %v", err)
	}
	if cfg.CheckInterval != 24*time.Hour {
		t.Fatalf("CheckInterval = %v; want 24h", cfg.CheckInterval)
	}
}

func TestLoadUpdaterConfigRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "updater.json")
	if err := os.WriteFile(path, []byte(`{"check_interval": "soon"`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadUpdaterConfig(path); err == nil {
		t.Fatal("LoadUpdaterConfig accepted invalid JSON")
	}
}

func TestSaveThenLoadUpdaterConfigRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "updater.json")
	want := UpdaterConfig{CheckInterval: 6 * time.Hour, MaxRetries: 2, NotifyOnUpdate: true}
	if err := SaveUpdaterConfig(want, path); err != nil {
		t.Fatalf("SaveUpdaterConfig: %v", err)
	}
	got, err := LoadUpdaterConfig(path)
	if err != nil {
		t.Fatalf("LoadUpdaterConfig: %v", err)
	}
	if got != want {
		t.Fatalf("round trip = %+v; want %+v", got, want)
	}
}

func TestSubscriptionStateAndFilesNeverHoldTheURL(t *testing.T) {
	const secret = "SECRET-SUB-TOKEN-7f3a"
	cs := &contentServer{}
	cs.set(http.StatusOK, "vless://id@example.com:443?security=tls#one\n")
	server := httptest.NewServer(cs)
	defer server.Close()
	u := newTestUpdater(t)
	sub := domain.Source{URL: server.URL + "/sub?token=" + secret, Enabled: true}

	if err := u.updateSubscription(context.Background(), sub); err != nil {
		t.Fatalf("updateSubscription: %v", err)
	}
	if err := u.saveState(); err != nil {
		t.Fatalf("saveState: %v", err)
	}
	id := domain.SourceID(sub.URL)
	state, ok := u.GetState(sub.URL)
	if !ok || state.Source != id || !state.Updated {
		t.Fatalf("state = %+v (ok=%v), want Source=%s", state, ok, id)
	}
	if states := u.GetAllStates(); len(states) != 1 || states[id].Source != id {
		t.Fatalf("states = %+v", states)
	}

	raw, err := os.ReadFile(u.stateFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{secret, "token=", "://", `"url"`} {
		if strings.Contains(string(raw), bad) {
			t.Fatalf("state file holds %q: %s", bad, raw)
		}
	}
	if !strings.Contains(string(raw), `"source": "`+id+`"`) {
		t.Fatalf("state file is not keyed/fielded by source ID: %s", raw)
	}

	entries, err := os.ReadDir(filepath.Join(u.paths.DataDir, "subscriptions"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != id+".txt" {
		t.Fatalf("subscription files = %v, want only %s.txt", entries, id)
	}
}

func TestLegacyStateURLsAreMigratedToSourceIDs(t *testing.T) {
	u := newTestUpdater(t)
	const legacyURL = "https://panel.example.com/sub/SECRET-TOKEN-123"
	const keyedURL = "https://example.com/other?key=SECRET-KEY-9"
	day := "2026-12-01T00:00:00Z"
	legacy := map[string]map[string]interface{}{
		legacyURL: {
			"url": legacyURL, "last_update": day, "last_hash": "sha256:abc", "last_configs": 2,
			"current_hash": "sha256:abc", "current_configs": 2, "updated": false,
			"error": `Get "` + legacyURL + `": dial tcp: connection refused`,
		},
		// Old entry without the "url" field: only the map key held the URL.
		keyedURL: {"last_update": day, "last_hash": "sha256:def"},
	}
	data, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(u.stateFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.stateFile, data, 0o644); err != nil {
		t.Fatal(err)
	}

	reloaded := newTestUpdater(t)
	reloaded.stateFile = u.stateFile
	if err := reloaded.loadState(); err != nil {
		t.Fatalf("loadState: %v", err)
	}
	id := domain.SourceID(legacyURL)
	states := reloaded.GetAllStates()
	state, ok := states[id]
	if !ok || len(states) != 2 {
		t.Fatalf("states after load = %+v, want 2 keyed by source ID", states)
	}
	if state.Source != id || state.LastHash != "sha256:abc" || state.LastConfigs != 2 || state.Updated {
		t.Fatalf("migrated state = %+v", state)
	}
	if !strings.Contains(state.Error, "connection refused") || strings.Contains(state.Error, "SECRET") || strings.Contains(state.Error, "panel.example.com") {
		t.Fatalf("stored error not redacted: %q", state.Error)
	}
	if got, ok := reloaded.GetState(legacyURL); !ok || got.Source != id {
		t.Fatalf("GetState(legacy URL) = %+v, %v", got, ok)
	}
	if got, ok := reloaded.GetState(keyedURL); !ok || got.LastHash != "sha256:def" || got.Source != domain.SourceID(keyedURL) {
		t.Fatalf("GetState(keyed URL) = %+v, %v", got, ok)
	}

	if err := reloaded.saveState(); err != nil {
		t.Fatalf("saveState: %v", err)
	}
	raw, err := os.ReadFile(u.stateFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"SECRET-TOKEN-123", "SECRET-KEY-9", "panel.example.com", "example.com", `"url"`} {
		if strings.Contains(string(raw), bad) {
			t.Fatalf("saved state still holds %q: %s", bad, raw)
		}
	}
}

func TestFetchErrorIsStoredWithoutTheURL(t *testing.T) {
	cs := &contentServer{}
	cs.set(http.StatusOK, "vless://id@example.com:443#one\n")
	server := httptest.NewServer(cs)
	sub := domain.Source{URL: server.URL + "/sub?token=SECRET-DEAD-TOKEN", Enabled: true}
	server.Close() // connection refused: net/http puts the URL in the error

	u := newTestUpdater(t)
	if err := u.updateSubscription(context.Background(), sub); err == nil {
		t.Fatal("updateSubscription succeeded against a closed server")
	}
	state, ok := u.GetState(sub.URL)
	if !ok || state.Error == "" {
		t.Fatalf("state after fetch failure = %+v, %v", state, ok)
	}
	if strings.Contains(state.Error, "SECRET-DEAD-TOKEN") || strings.Contains(state.Error, server.URL) || strings.Contains(state.Error, "/sub") {
		t.Fatalf("stored error leaks the subscription URL: %q", state.Error)
	}
}

// newTestUpdater builds an Updater whose fetch client does not retry, so a
// failing source fails fast instead of waiting on back-off delays.
func newTestUpdater(t *testing.T) *Updater {
	t.Helper()
	fc := fetch.DefaultConfig()
	fc.Retries = 0
	fc.RetryBaseDelay = time.Millisecond
	fc.Timeout = 5 * time.Second
	fc.HeaderTimeout = 5 * time.Second
	client, err := fetch.NewClient(fc)
	if err != nil {
		t.Fatalf("fetch.NewClient: %v", err)
	}
	logger := logging.NewLogger()
	logger.SetLevel(logging.LevelFatal + 1) // keep test output quiet
	paths := config.DefaultPaths(t.TempDir())
	return &Updater{
		config:    UpdaterConfig{CheckInterval: time.Hour, MaxRetries: 0},
		paths:     paths,
		logger:    logger,
		client:    client,
		stateFile: filepath.Join(paths.DataDir, "state", "updater_state.json"),
		states:    make(map[string]SubscriptionState),
		stopChan:  make(chan struct{}),
	}
}

type contentServer struct {
	mu     sync.Mutex
	body   string
	status int
}

func (s *contentServer) set(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.body = status, body
}

func (s *contentServer) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.WriteHeader(s.status)
	_, _ = w.Write([]byte(s.body))
}

func TestUpdateSubscriptionDetectsChangesAndSavesContent(t *testing.T) {
	cs := &contentServer{}
	server := httptest.NewServer(cs)
	defer server.Close()
	u := newTestUpdater(t)
	sub := domain.Source{URL: server.URL + "/sub", Enabled: true}
	ctx := context.Background()

	first := "vless://id@example.com:443?security=tls&type=ws#one\ntrojan://secret@b.example.com:443?sni=b.example.com#two\n"
	cs.set(http.StatusOK, first)
	if err := u.updateSubscription(ctx, sub); err != nil {
		t.Fatalf("first update: %v", err)
	}
	state, ok := u.GetState(sub.URL)
	if !ok || !state.Updated || state.CurrentConfigs != 2 || state.Error != "" {
		t.Fatalf("after first fetch state = %+v", state)
	}
	saved := filepath.Join(u.paths.DataDir, "subscriptions", domain.SourceID(sub.URL)+".txt")
	data, err := os.ReadFile(saved)
	if err != nil || string(data) != first {
		t.Fatalf("saved content = %q, %v", data, err)
	}
	if got := u.GetUpdatedSubscriptions(); len(got) != 1 || got[0].Source != domain.SourceID(sub.URL) {
		t.Fatalf("GetUpdatedSubscriptions = %+v", got)
	}

	// Same content again: not an update.
	if err := u.updateSubscription(ctx, sub); err != nil {
		t.Fatalf("second update: %v", err)
	}
	if state, _ := u.GetState(sub.URL); state.Updated {
		t.Fatalf("unchanged content marked as updated: %+v", state)
	}

	// New content: an update with the new count.
	cs.set(http.StatusOK, "vless://id@example.com:443?security=tls&type=ws#only\n")
	if err := u.updateSubscription(ctx, sub); err != nil {
		t.Fatalf("third update: %v", err)
	}
	if state, _ := u.GetState(sub.URL); !state.Updated || state.CurrentConfigs != 1 {
		t.Fatalf("changed content state = %+v", state)
	}

	u.ResetUpdatedFlags()
	if got := u.GetUpdatedSubscriptions(); len(got) != 0 {
		t.Fatalf("after ResetUpdatedFlags = %+v", got)
	}
}

func TestUpdateSubscriptionRecordsHTTPErrors(t *testing.T) {
	cs := &contentServer{}
	cs.set(http.StatusInternalServerError, "boom")
	server := httptest.NewServer(cs)
	defer server.Close()
	u := newTestUpdater(t)
	sub := domain.Source{URL: server.URL + "/broken", Enabled: true}

	if err := u.updateSubscription(context.Background(), sub); err == nil {
		t.Fatal("updateSubscription succeeded on HTTP 500")
	}
	state, ok := u.GetState(sub.URL)
	if !ok || state.Error == "" || state.Updated {
		t.Fatalf("state after HTTP 500 = %+v", state)
	}
}

func TestAddAndRemoveSubscriptionPersistState(t *testing.T) {
	u := newTestUpdater(t)
	const url = "https://example.com/a"
	if err := u.AddSubscription(url); err != nil {
		t.Fatalf("AddSubscription: %v", err)
	}
	// Adding twice keeps a single entry.
	if err := u.AddSubscription(url); err != nil {
		t.Fatalf("AddSubscription again: %v", err)
	}

	reloaded := newTestUpdater(t)
	reloaded.stateFile = u.stateFile
	if err := reloaded.loadState(); err != nil {
		t.Fatalf("loadState: %v", err)
	}
	if states := reloaded.GetAllStates(); len(states) != 1 {
		t.Fatalf("reloaded states = %+v", states)
	}

	if err := u.RemoveSubscription(url); err != nil {
		t.Fatalf("RemoveSubscription: %v", err)
	}
	if err := reloaded.loadState(); err != nil {
		t.Fatalf("loadState: %v", err)
	}
	if states := reloaded.GetAllStates(); len(states) != 0 {
		t.Fatalf("states after remove = %+v", states)
	}
}

func TestLoadStateRejectsCorruptFile(t *testing.T) {
	u := newTestUpdater(t)
	if err := os.MkdirAll(filepath.Dir(u.stateFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.stateFile, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := u.loadState(); err == nil {
		t.Fatal("loadState accepted a corrupt state file")
	}
}

func TestGetAllStatesReturnsACopy(t *testing.T) {
	u := newTestUpdater(t)
	u.states["x"] = SubscriptionState{Source: "x"}
	copied := u.GetAllStates()
	delete(copied, "x")
	if got, ok := u.GetAllStates()["x"]; !ok || got.Source != "x" {
		t.Fatal("changing the returned map changed the updater's state")
	}
}
