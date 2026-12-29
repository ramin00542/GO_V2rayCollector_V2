package health

import (
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestQuarantineCriteria(t *testing.T) {
	now := time.Date(2026, 12, 27, 21, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		record Record
		want   bool
	}{
		{"healthy", Record{Status: StatusActive, LastCheckedAt: now}, false},
		{"few failures", Record{Status: StatusUnknown, ConsecutiveFailures: 4, LastCheckedAt: now}, false},
		{"many failures", Record{Status: StatusUnknown, ConsecutiveFailures: 5, LastCheckedAt: now}, true},
		{"dead 404 never worked", Record{Status: StatusNotFound, LastCheckedAt: now}, true},
		{"inactive old success", Record{Status: StatusInactive, LastCheckedAt: now, LastSuccessfulAt: now.AddDate(0, 0, -30)}, true},
		{"inactive recent success", Record{Status: StatusInactive, LastCheckedAt: now, LastSuccessfulAt: now.AddDate(0, 0, -1)}, false},
		{"zero yield", Record{Status: StatusActive, LastCheckedAt: now, TestedConfigs: 19, WorkingConfigs: 0}, true},
		{"small sample zero yield", Record{Status: StatusActive, LastCheckedAt: now, TestedConfigs: 5, WorkingConfigs: 0}, false},
		{"some yield", Record{Status: StatusActive, LastCheckedAt: now, TestedConfigs: 100, WorkingConfigs: 3}, false},
	}
	for _, tc := range cases {
		if got, _ := tc.record.QuarantineReason(now); got != tc.want {
			t.Errorf("%s: quarantined=%v want %v", tc.name, got, tc.want)
		}
	}
}

func TestSkipScanProbeInterval(t *testing.T) {
	now := time.Date(2026, 12, 27, 21, 0, 0, 0, time.UTC)
	dead := Record{Status: StatusNotFound, LastCheckedAt: now.Add(-time.Hour)}
	if !dead.SkipScan(now) {
		t.Fatal("recently checked quarantined entry must be skipped")
	}
	dead.LastCheckedAt = now.Add(-25 * time.Hour)
	if dead.SkipScan(now) {
		t.Fatal("daily probe must be allowed after 24h")
	}
}

func TestFailuresCountEveryNonActive(t *testing.T) {
	now := time.Date(2026, 12, 27, 21, 0, 0, 0, time.UTC)
	record := Record{}
	for _, status := range []Status{StatusNotFound, StatusInactive, StatusUnknown} {
		record = update(record, status, "x", now)
	}
	if record.ConsecutiveFailures != 3 {
		t.Fatalf("failures=%d want 3", record.ConsecutiveFailures)
	}
	record = update(record, StatusActive, "", now)
	if record.ConsecutiveFailures != 0 {
		t.Fatal("success must clear failures (automatic reactivation)")
	}
}

func TestFormatReportListsQuarantined(t *testing.T) {
	report := FormatReport("Source health check", []CheckResult{
		{Target: "https://dead.example/sub", Status: StatusNotFound, Quarantined: true, Reason: "dead: not_found"},
		{Target: "https://live.example/sub", Status: StatusActive},
	})
	// Sources are listed by their short ID, never by URL (R-07).
	if !strings.Contains(report, "Quarantined (1)") || !strings.Contains(report, domain.SourceID("https://dead.example/sub")) || strings.Contains(report, "dead.example") {
		t.Fatalf("report missing quarantine section:\n%s", report)
	}
}
