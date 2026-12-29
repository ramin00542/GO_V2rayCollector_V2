package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestUpsertTracksObservationsAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)
	config := domain.ParsedConfig{Value: "vless://id@example.com:443?security=tls", Protocol: domain.ProtocolVLESS, Fingerprint: "fingerprint"}
	if !store.Upsert(config, domain.SourceTelegram, "example", now) {
		t.Fatal("first insert must be new")
	}
	if store.Upsert(config, domain.SourceSubscription, "", now.Add(time.Minute)) {
		t.Fatal("second insert must be duplicate")
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := reopened.Data().Entries["fingerprint"]
	if len(entry.Observations) != 2 {
		t.Fatalf("got %d observations", len(entry.Observations))
	}
}

// TestSaveOmitsRedundantFingerprint checks that the copy of the fingerprint
// stored inside each entry is not written (it repeats the map key), that
// the in-memory entry keeps it, and that Open restores it.
func TestSaveOmitsRedundantFingerprint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)
	config := domain.ParsedConfig{Value: "vless://id@example.com:443?security=tls", Protocol: domain.ProtocolVLESS, Fingerprint: "fp-1"}
	store.Upsert(config, domain.SourceTelegram, "example", now)
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"fingerprint"`) {
		t.Fatalf("saved state still repeats the fingerprint field: %s", raw)
	}
	if got := store.Data().Entries["fp-1"].Fingerprint; got != "fp-1" {
		t.Fatalf("Save must not clear the in-memory fingerprint, got %q", got)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Data().Entries["fp-1"].Fingerprint; got != "fp-1" {
		t.Fatalf("Open must restore the fingerprint from the key, got %q", got)
	}
}

// TestOpenFingerprintCompatibility reads both the legacy layout (fingerprint
// inside the entry) and the current one (only the map key).
func TestOpenFingerprintCompatibility(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	legacy := `{"current_day":"2026-12-20","entries":{
		"legacy-fp":{"value":"vless://a@b:443","protocol":"vless","fingerprint":"legacy-fp","first_seen_at":"2026-12-20T00:00:00Z","last_seen_at":"2026-12-20T00:00:00Z","observations":{}},
		"new-fp":{"value":"vless://c@d:443","protocol":"vless","first_seen_at":"2026-12-20T00:00:00Z","last_seen_at":"2026-12-20T00:00:00Z","observations":{}}}}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, fp := range []string{"legacy-fp", "new-fp"} {
		if got := store.Data().Entries[fp].Fingerprint; got != fp {
			t.Errorf("entry %s: fingerprint = %q", fp, got)
		}
	}
}
