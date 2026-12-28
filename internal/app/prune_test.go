package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestOutputDirsFollowSettings(t *testing.T) {
	off := false
	var settings domain.CollectorSettings
	all := strings.Join(OutputDirs(settings), ",")
	for _, want := range []string{"temporary", "index.json", "best", "working", "split", "residential", "ai", "cdn_clean", "clash", "singbox"} {
		if !strings.Contains(","+all+",", ","+want+",") {
			t.Errorf("default settings must keep %s (got %s)", want, all)
		}
	}
	settings.Quality.CDNClean.Enabled = &off
	if strings.Contains(strings.Join(OutputDirs(settings), ","), "cdn_clean") {
		t.Error("a disabled feature's folder must not be kept")
	}
	settings.Quality.Enabled = &off
	if got := strings.Join(OutputDirs(settings), ","); got != "temporary,mtproto" {
		t.Errorf("quality off keeps temporary and mtproto, got %s", got)
	}
}

func TestPruneGeneratedEnforcesArchiveRetention(t *testing.T) {
	paths := config.DefaultPaths(t.TempDir())
	now := time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)
	for _, rel := range []string{"archive/daily/2026-11-01/a.txt", "archive/daily/2026-12-26/a.txt", "archive/all/a.txt", "output/best/a.txt", "output/temporary/telegram/channels/https:/t.me/s/x/vless.txt", "output/legacy/a.txt", "output/index.json", "output/stale.txt"} {
		full := filepath.Join(paths.Root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var settings domain.CollectorSettings
	settings.Retention.DailyDays = 30
	pruneGenerated(paths, settings, now)
	for rel, want := range map[string]bool{
		"archive/daily/2026-11-01": false, "archive/daily/2026-12-26": true, "archive/all": true,
		"output/best": true, "output/legacy": false, "output/temporary": true,
		"output/index.json": true, "output/stale.txt": false,
	} {
		_, err := os.Stat(filepath.Join(paths.Root, filepath.FromSlash(rel)))
		if exists := err == nil; exists != want {
			t.Errorf("%s exists=%t, want %t", rel, exists, want)
		}
	}
}
