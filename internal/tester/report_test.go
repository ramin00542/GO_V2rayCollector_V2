package tester

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// A subscription link can carry a personal token. Report names and paths
// must therefore be derived from the source ID, never from the URL.
func TestSubscriptionReportFilesUseSourceID(t *testing.T) {
	const secret = "SECRET-SUB-TOKEN-42"
	subURL := "https://panel.example.com/sub/" + secret + "?token=" + secret
	out := t.TempDir()

	if err := SaveSubscriptionTestReport(TestReport{}, subURL, out); err != nil {
		t.Fatalf("SaveSubscriptionTestReport: %v", err)
	}
	want := "subscription_" + domain.SourceID(subURL)
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("saved %d files, want json+md", len(entries))
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.Contains(name, secret) || strings.Contains(name, "panel.example.com") || strings.Contains(name, "token") {
			t.Fatalf("report file name leaks the subscription URL: %q", name)
		}
		if name != want+".json" && name != want+".md" {
			t.Fatalf("report file name = %q, want %s.json or .md", name, want)
		}
	}

	reportPath := GetSubscriptionReportPath(out, subURL)
	base := filepath.Base(reportPath)
	if !strings.HasPrefix(base, want+"_") {
		t.Fatalf("GetSubscriptionReportPath = %q, want prefix %s_", base, want)
	}
	if strings.Contains(base, secret) || strings.Contains(base, "panel.example.com") {
		t.Fatalf("GetSubscriptionReportPath leaks the subscription URL: %q", base)
	}

	// An empty URL still yields a usable generated name.
	fallback := filepath.Base(GetSubscriptionReportPath(out, ""))
	if fallback == "" || strings.Contains(fallback, "src-") {
		t.Fatalf("GetSubscriptionReportPath(\"\") = %q", fallback)
	}
}

// Individual config reports used the config link itself as file name; the
// link embeds credentials, so the name is a hash of the config instead.
func TestIndividualConfigReportNamesAreHashed(t *testing.T) {
	out := t.TempDir()
	first := "vless://11111111-2222-3333-4444-555555555555@example.com:443?security=tls#one"
	second := "trojan://SECRET-PASSWORD@example.com:443?sni=example.com#two"
	results := []ConfigTestResult{
		{ConfigValue: first, ConfigType: "vless", TestTimestamp: time.Now().UTC()},
		{ConfigValue: second, ConfigType: "trojan", TestTimestamp: time.Now().UTC()},
	}

	if err := SaveIndividualConfigReports(results, out); err != nil {
		t.Fatalf("SaveIndividualConfigReports: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(out, "configs"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("saved %d individual reports, want 2", len(entries))
	}
	names := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		names[name] = true
		for _, bad := range []string{"vless", "trojan", "11111111", "SECRET", "example.com", "://"} {
			if strings.Contains(name, bad) {
				t.Fatalf("individual report name leaks the config: %q", name)
			}
		}
	}
	for _, value := range []string{first, second} {
		if want := configReportName(value) + ".json"; !names[want] {
			t.Fatalf("missing report %q in %v", want, names)
		}
	}
	if configReportName(first) == configReportName(second) {
		t.Fatal("different configs map to the same report name")
	}
	if configReportName("   ") != "" {
		t.Fatal("blank config must yield an empty name (caller falls back)")
	}
}
