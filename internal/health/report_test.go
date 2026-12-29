package health

import (
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestFormatReportNeverShowsSourceURLs(t *testing.T) {
	source := "https://panel.example.com:2096/sub/FAKEtoken0123456789abcdefFAKE"
	results := []CheckResult{
		// Older callers passed the URL itself as the target.
		{Target: source, Status: StatusNotFound, Quarantined: true, Reason: "dead: not_found"},
		{Target: domain.SourceID("https://example.com/other.txt"), Status: StatusUnknown, Quarantined: true, Reason: "consecutive failures"},
		{Target: "some_channel", Status: StatusInactive, Quarantined: true, Reason: "dead: inactive_no_config"},
	}
	report := FormatReport("Source health check", results)
	if strings.Contains(report, "FAKEtoken") || strings.Contains(report, "panel.example.com") || strings.Contains(report, "://") {
		t.Fatal("report shows a source URL")
	}
	for _, want := range []string{domain.SourceID(source), domain.SourceID("https://example.com/other.txt"), "some_channel", "Quarantined (3)"} {
		if !strings.Contains(report, want) {
			t.Fatalf("report is missing %q", want)
		}
	}
}
