package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// Sighting timestamps are day-granular so unchanged entries stay
// byte-identical between runs; otherwise every bot commit rewrites the
// whole state file and the repository history grows without bound.
func TestUpsertTruncatesSightingToDay(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "configs.json"))
	if err != nil {
		t.Fatal(err)
	}
	config := domain.ParsedConfig{Value: "ss://x", Protocol: "shadowsocks", Fingerprint: "fp1"}
	at := time.Date(2026, 12, 27, 16, 40, 31, 123456789, time.UTC)
	store.Upsert(config, domain.SourceTelegram, "example", at)
	entry := store.Data().Entries["fp1"]
	want := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	if !entry.FirstSeenAt.Equal(want) || !entry.LastSeenAt.Equal(want) {
		t.Fatalf("sighting not day-truncated: first=%v last=%v", entry.FirstSeenAt, entry.LastSeenAt)
	}
	// A second sighting the same day changes nothing on disk.
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(filepath.Join(filepath.Dir(store.path), "configs.json"))
	store.Upsert(config, domain.SourceTelegram, "example", at.Add(20*time.Minute))
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(filepath.Join(filepath.Dir(store.path), "configs.json"))
	if string(first) != string(second) {
		t.Fatal("same-day re-sighting changed the state file")
	}
	if strings.Contains(string(first), "\n  ") {
		t.Fatal("state file is pretty-printed; want compact JSON")
	}
}

// Dead candidates must be pruned, not kept forever.
func TestCandidatePruneRemovesDeadRecords(t *testing.T) {
	store, err := OpenCandidates(filepath.Join(t.TempDir(), "candidates.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	old := now.AddDate(0, 0, -40)
	store.data.Candidates = map[string]Candidate{
		"channel:dead":  {ID: "channel:dead", Status: CandidateNotFound, FirstSeenAt: old, LastSeenAt: old},
		"channel:empty": {ID: "channel:empty", Status: CandidateNoConfig, FirstSeenAt: old, LastSeenAt: old},
		"channel:gone":  {ID: "channel:gone", Status: CandidateExpired, FirstSeenAt: old, LastSeenAt: old},
		"channel:live":  {ID: "channel:live", Status: CandidateQualified, FirstSeenAt: old, LastSeenAt: now},
		"channel:fresh": {ID: "channel:fresh", Status: CandidateNotFound, FirstSeenAt: now, LastSeenAt: now},
	}
	store.Prune(now.AddDate(0, 0, -14), 14)
	got := store.Data().Candidates
	if len(got) != 2 {
		t.Fatalf("want live+fresh kept, got %v", got)
	}
	if _, ok := got["channel:live"]; !ok {
		t.Fatal("qualified candidate pruned")
	}
	if _, ok := got["channel:fresh"]; !ok {
		t.Fatal("recently seen candidate pruned")
	}
}
