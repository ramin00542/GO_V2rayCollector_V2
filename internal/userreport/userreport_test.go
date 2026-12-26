package userreport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
)

func TestRenderIsOrganizedByNeed(t *testing.T) {
	summary := quality.Summary{Engine: "xray", Outputs: quality.OutputStats{
		Best: map[int]int{200: 120, 50: 50}, Working: 120, LowPing: 100, AIOK: 7, Residential: 3, ResidentialIPs: 2, Clean: 9,
		WorkingByCountry: map[string]int{"DE": 40, "US": 60}, ResidentialByCountry: map[string]int{"US": 3},
		WorkingByProtocol: map[string]int{"vless": 80, "ss": 40}, ClashCount: 100, SingBoxSize: 100,
	}, Channels: []quality.ChannelScore{{Name: "good_chan", Working: 30}}}
	providers := []domain.ProviderResult{
		{SourceURL: "https://t.me/s/a", SourceKind: domain.SourceTelegram, Accepted: 10},
		{SourceURL: "https://example.com/sub", SourceKind: domain.SourceSubscription, Error: "timeout"},
	}
	at := time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC)
	page := Render(Input{GeneratedAt: at, Repository: "o/r", Branch: "main", Quality: summary, Providers: providers, Discovery: &Discovery{NewCandidates: 4}})
	for _, want := range []string{
		"2026-12-27 01:30", "2026-12-26 22:00 UTC",
		"https://raw.githubusercontent.com/o/r/main/output/best/best_50_base64.txt",
		"https://cdn.jsdelivr.net/gh/o/r@main/output/best/best_50_base64.txt",
		"output/best/low_ping_base64.txt", "output/ai/configs_base64.txt", "output/residential/configs_base64.txt",
		"output/working/countries/US_base64.txt", "output/residential/countries/US_base64.txt",
		"output/working/protocols/vless_base64.txt", "output/clash/best.yaml", "output/singbox/best.json",
		"good_chan", "https://example.com/sub", "English (short)",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("page is missing %q\n%s", want, page)
		}
	}
	// Countries are ordered by count: US (60) before DE (40).
	if strings.Index(page, "| 🇺🇸 US") > strings.Index(page, "| 🇩🇪 DE") {
		t.Fatal("countries must be sorted by working count")
	}
	path := filepath.Join(t.TempDir(), "reports", "README.md")
	if err := Write(path, Input{GeneratedAt: at, Quality: summary}); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(path)
	if !strings.Contains(string(content), DefaultRepository) {
		t.Fatal("default repository must be used")
	}
}

func TestRenderCDNCleanSection(t *testing.T) {
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	without := Render(Input{GeneratedAt: at, Repository: "o/r", Branch: "main"})
	if strings.Contains(without, "cdn_clean") {
		t.Fatal("the Cloudflare section must be hidden when the scan did not run")
	}
	page := Render(Input{GeneratedAt: at, Repository: "o/r", Branch: "main", Quality: quality.Summary{CDN: quality.CDNStats{Ran: true, Clean: 20, Working: 7}}})
	for _, want := range []string{"Cloudflare", "output/cdn_clean/configs_base64.txt", "output/cdn_clean/ips.txt", "اپراتور"} {
		if !strings.Contains(page, want) {
			t.Fatalf("missing %q", want)
		}
	}
}
