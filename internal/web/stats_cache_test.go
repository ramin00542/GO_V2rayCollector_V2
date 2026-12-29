package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

// newStatsFixture writes a state file with the given number of VLESS entries
// and returns the paths pointing at it.
func newStatsFixture(t *testing.T, entries int) Paths {
	t.Helper()
	root := t.TempDir()
	paths := Paths{
		Root:       root,
		DataDir:    filepath.Join(root, "data"),
		ReportsDir: filepath.Join(root, "data", "reports"),
	}
	if err := os.MkdirAll(filepath.Join(paths.DataDir, "state"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.ReportsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeStatsState(t, paths, entries)
	return paths
}

func writeStatsState(t *testing.T, paths Paths, count int) {
	t.Helper()
	data := state.Data{Entries: map[string]state.Entry{}}
	for i := 0; i < count; i++ {
		fp := "fp-" + time.Duration(i).String()
		data.Entries[fp] = state.Entry{
			Fingerprint: fp,
			Protocol:    "vless",
			Value:       "vless://example",
			LastSeenAt:  time.Unix(int64(i), 0).UTC(),
		}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.DataDir, "state", "configs.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestGetStatsConcurrentRequests exercises the cache from many goroutines at
// once. Run with -race; the old unsynchronised map panicked or raced here.
func TestGetStatsConcurrentRequests(t *testing.T) {
	paths := newStatsFixture(t, 25)
	h := NewAPIHandler(paths)

	const workers = 32
	var wg sync.WaitGroup
	results := make([]StatsResponse, workers)
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = h.GetStats()
		}(i)
	}
	wg.Wait()

	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Fatalf("worker %d: %v", i, errs[i])
		}
		if results[i].TotalConfigs != 25 {
			t.Fatalf("worker %d total = %d, want 25", i, results[i].TotalConfigs)
		}
		if got := results[i].ProtocolDistribution["vless"]; got != 25 {
			t.Fatalf("worker %d vless = %d, want 25", i, got)
		}
	}
}

// TestGetStatsCacheRespectsTTL checks that an entry is reused within its TTL
// and recomputed once the TTL has elapsed.
func TestGetStatsCacheRespectsTTL(t *testing.T) {
	paths := newStatsFixture(t, 2)
	h := NewAPIHandler(paths)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	h.now = func() time.Time { return now }

	first, err := h.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if first.TotalConfigs != 2 {
		t.Fatalf("first total = %d, want 2", first.TotalConfigs)
	}

	// Change the underlying state but stay inside the TTL.
	writeStatsState(t, paths, 5)
	now = now.Add(h.cacheTTL - time.Second)
	cached, err := h.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if cached.TotalConfigs != 2 {
		t.Fatalf("within TTL total = %d, want cached 2", cached.TotalConfigs)
	}

	// Move past the TTL: the new state must be picked up.
	now = now.Add(2 * time.Second)
	fresh, err := h.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if fresh.TotalConfigs != 5 {
		t.Fatalf("after TTL total = %d, want 5", fresh.TotalConfigs)
	}
}

// TestGetStatsReturnsIsolatedCopies makes sure a caller mutating the maps
// cannot corrupt the cached response seen by other callers.
func TestGetStatsReturnsIsolatedCopies(t *testing.T) {
	paths := newStatsFixture(t, 3)
	h := NewAPIHandler(paths)

	first, err := h.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	first.ProtocolDistribution["tampered"] = 99
	delete(first.ProtocolDistribution, "vless")

	second, err := h.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := second.ProtocolDistribution["tampered"]; ok {
		t.Fatal("cached stats were mutated through a returned map")
	}
	if second.ProtocolDistribution["vless"] != 3 {
		t.Fatalf("vless = %d, want 3", second.ProtocolDistribution["vless"])
	}
}

// TestGetStatsIncludesLatestReport checks the report parsing path still works
// after the cache refactor.
func TestGetStatsIncludesLatestReport(t *testing.T) {
	paths := newStatsFixture(t, 4)
	report := `{"total_configs":4,"valid_configs":4,"working_configs":2,"config_results":[
		{"site_results":{"a.example":{"success":true},"b.example":{"success":false}}},
		{"site_results":{"a.example":{"success":true},"b.example":{"success":true}}}
	]}`
	if err := os.WriteFile(filepath.Join(paths.ReportsDir, "config_test_20260101.json"), []byte(report), 0o644); err != nil {
		t.Fatal(err)
	}
	h := NewAPIHandler(paths)
	stats, err := h.GetStats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.WorkingConfigs != 2 || stats.TestSuccessRate != 50 {
		t.Fatalf("working = %d, rate = %v, want 2 and 50", stats.WorkingConfigs, stats.TestSuccessRate)
	}
	if got := stats.SiteAccessibility["a.example"]; got.Tested != 2 || got.Success != 2 || got.Rate != 100 {
		t.Fatalf("a.example = %+v", got)
	}
	if got := stats.SiteAccessibility["b.example"]; got.Tested != 2 || got.Success != 1 || got.Rate != 50 {
		t.Fatalf("b.example = %+v", got)
	}
}
