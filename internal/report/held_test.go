package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

func TestCollectorStatsReportsHeldProxiesAndSkippedLinks(t *testing.T) {
	paths := config.DefaultPaths(t.TempDir())
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	if err := Write(paths, RunResult{StartedAt: at, FinishedAt: at, Rejected: 3, SkippedWeb: 41, HeldHTTPProxies: 7}, state.CandidateData{}); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(paths.ReportsDir, "collector_stats.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| Rejected candidates | `3` |", "| Skipped web/subscription links (not configs) | `41` |", "| HTTP/HTTPS proxies with credentials (held, not published) | `7` |"} {
		if !strings.Contains(string(content), want) {
			t.Fatalf("collector_stats.md is missing %q", want)
		}
	}
	history, _ := os.ReadFile(filepath.Join(paths.ReportsDir, "history.csv"))
	if !strings.HasPrefix(string(history), "timestamp,new_fingerprints,requests,succeeded,failed,accepted,rejected\n") {
		t.Fatal("history.csv columns must not change")
	}
}
