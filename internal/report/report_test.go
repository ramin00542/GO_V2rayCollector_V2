package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

func TestWriteRemovesLegacyReportsAndCapsHistory(t *testing.T) {
	paths := config.DefaultPaths(t.TempDir())
	if err := os.MkdirAll(paths.ReportsDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range append([]string{"quality.md", "README.md"}, Legacy...) {
		if err := os.WriteFile(filepath.Join(paths.ReportsDir, name), []byte("old\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var history strings.Builder
	history.WriteString("timestamp,new_fingerprints,requests,succeeded,failed,accepted,rejected\n")
	for i := 0; i < HistoryRows+50; i++ {
		history.WriteString(fmt.Sprintf("old-%d,0,0,0,0,0,0\n", i))
	}
	if err := os.WriteFile(filepath.Join(paths.ReportsDir, "history.csv"), []byte(history.String()), 0644); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
	if err := Write(paths, RunResult{StartedAt: at, FinishedAt: at, NewConfigs: 3}, state.CandidateData{}); err != nil {
		t.Fatal(err)
	}
	for _, name := range Legacy {
		if _, err := os.Stat(filepath.Join(paths.ReportsDir, name)); !os.IsNotExist(err) {
			t.Errorf("legacy report %s was not removed", name)
		}
	}
	for _, name := range []string{"quality.md", "README.md", "collector_stats.md"} {
		if _, err := os.Stat(filepath.Join(paths.ReportsDir, name)); err != nil {
			t.Errorf("%s must exist: %v", name, err)
		}
	}
	stats, _ := os.ReadFile(filepath.Join(paths.ReportsDir, "collector_stats.md"))
	if !strings.Contains(string(stats), "## Discovery Queue") {
		t.Error("collector_stats.md must carry the discovery summary")
	}
	content, _ := os.ReadFile(filepath.Join(paths.ReportsDir, "history.csv"))
	lines := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(lines) != HistoryRows+1 || !strings.HasPrefix(lines[0], "timestamp,") {
		t.Fatalf("history must keep the header and %d rows, got %d lines", HistoryRows, len(lines))
	}
	if !strings.HasPrefix(lines[len(lines)-1], "2026-12-27T08:00:00Z,3,") || strings.Contains(string(content), "old-0,") {
		t.Fatal("history must keep the newest rows")
	}
}
