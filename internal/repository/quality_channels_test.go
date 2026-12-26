package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestDisableAndReenableChannels(t *testing.T) {
	path := filepath.Join(t.TempDir(), "channels.csv")
	content := "url,enabled,note\nhttps://t.me/s/one,true,auto-discovered\nhttps://t.me/s/two,true,\nhttps://t.me/s/three,false,manual\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	changed, err := DisableChannels(path, []string{"one", "three", "missing"}, "2026-01-01 ratio<0.02")
	if err != nil || len(changed) != 1 || changed[0] != "one" {
		t.Fatalf("only enabled channels change: %v %v", changed, err)
	}
	channels, _ := LoadChannels(path)
	if channels[0].Enabled || channels[0].Note != AutoDisabledNote+" 2026-01-01 ratio<0.02 (was: auto-discovered)" {
		t.Fatalf("unexpected disabled channel %+v", channels[0])
	}
	restored, err := ReenableAutoDisabled(path)
	if err != nil || len(restored) != 1 {
		t.Fatalf("restore: %v %v", restored, err)
	}
	channels, _ = LoadChannels(path)
	if !channels[0].Enabled || channels[0].Note != "auto-discovered" {
		t.Fatalf("note must be restored: %+v", channels[0])
	}
	if channels[2].Enabled {
		t.Fatal("manually disabled channels stay disabled")
	}
}

func TestQualitySettingsDefaultsAndValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "collector.json")
	base := `{"version":1,"retention":{"daily_days":30,"rolling_days":7},"output":{},"discovery":{"channel_candidate_fetch_budget":1,"source_candidate_fetch_budget":1,"qualified_target":1,"promotion_success_count":1,"promotion_min_interval_hours":1,"candidate_expiry_days":1,"dormant_after_days":1}`
	if err := os.WriteFile(path, []byte(base+"}"), 0644); err != nil {
		t.Fatal(err)
	}
	settings, err := LoadCollectorSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	q := settings.Quality
	if q.Tester.Mode != "auto" || q.Tester.Concurrency != 16 || q.Tester.BudgetSeconds != 480 || len(q.BestSizes) != 2 || q.History.RemoveAfterFailures != 3 || len(q.CleanIP.DNSBL) == 0 {
		t.Fatalf("defaults not applied: %+v", q)
	}
	if c := q.CDNClean; !domain.On(c.Enabled) || c.SNI != "speed.cloudflare.com" || c.SampleSize != 1000 || c.ScanSeconds != 45 || c.Port != 443 {
		t.Fatalf("cdn_clean defaults not applied: %+v", c)
	}
	// The budget check also lets a disabled scanner have any timings.
	if err := os.WriteFile(path, []byte(base+`,"quality":{"total_budget_seconds":200,"cdn_clean":{"enabled":false,"scan_seconds":60,"test_seconds":60}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCollectorSettings(path); err != nil {
		t.Fatalf("a disabled cdn_clean must not be budget-checked: %v", err)
	}
	for _, bad := range []string{
		`,"quality":{"tester":{"mode":"magic"}}}`,
		`,"quality":{"tester":{"budget_seconds":5000}}}`,
		`,"quality":{"tester":{"probe_urls":["ftp://x"]}}}`,
		`,"quality":{"clean_ip":{"dnsbl":["bad zone"]}}}`,
		`,"quality":{"cdn_clean":{"ranges_url":"http://example.com/ips"}}}`,
		`,"quality":{"cdn_clean":{"scan_seconds":90}}}`,
		`,"quality":{"cdn_clean":{"sample_size":5000}}}`,
		`,"quality":{"total_budget_seconds":200,"cdn_clean":{"scan_seconds":60,"test_seconds":60}}}`,
	} {
		if err := os.WriteFile(path, []byte(base+bad), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadCollectorSettings(path); err == nil {
			t.Fatalf("expected validation error for %s", bad)
		}
	}
}
