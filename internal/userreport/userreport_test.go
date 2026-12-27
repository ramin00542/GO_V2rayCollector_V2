package userreport

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func subscription(t *testing.T, root, rel string, lines ...string) {
	t.Helper()
	plain := strings.Join(lines, "\n")
	write(t, root, "output/"+rel+".txt", plain+"\n")
	write(t, root, "output/"+rel+"_base64.txt", base64.StdEncoding.EncodeToString([]byte(plain))+"\n")
}

// fixture writes a typical run's outputs. clean_ip is deliberately missing
// (feature off) and residential has no country files for US.
func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	subscription(t, root, "best/best_50", "vless://a#top1", "vless://b#top2", "trojan://c#top3", "ss://d#top4")
	subscription(t, root, "best/best_200", "vless://a", "vless://b", "trojan://c", "ss://d")
	subscription(t, root, "best/low_ping", "vless://a")
	subscription(t, root, "working/all", "vless://a", "vless://b", "trojan://c", "ss://d")
	subscription(t, root, "working/countries/DE", "vless://a", "vless://b")
	subscription(t, root, "working/countries/US", "ss://d")
	subscription(t, root, "working/protocols/vless", "vless://a", "vless://b")
	subscription(t, root, "working/protocols/ss", "ss://d")
	subscription(t, root, "residential/configs", "vless://a")
	subscription(t, root, "residential/countries/DE", "vless://a")
	subscription(t, root, "ai/configs", "vless://b")
	subscription(t, root, "cdn_clean/configs", "vless://cf1", "vless://cf2")
	write(t, root, "output/cdn_clean/ips.txt", "104.16.0.1\n104.16.0.2\n")
	write(t, root, "output/clash/best.yaml", "proxies:\n  - {\"name\":\"a\"}\n  - {\"name\":\"b\"}\n")
	write(t, root, "output/singbox/best.json", `{"outbounds":[{"type":"vless","server":"1.2.3.4"}]}`)
	write(t, root, "output/temporary/telegram_all.txt", "vless://a\n")
	write(t, root, "reports/quality.md", "# q\n")
	return root
}

var linkPattern = regexp.MustCompile(`https://(raw\.githubusercontent\.com/o/r/main|cdn\.jsdelivr\.net/gh/o/r@main|o\.github\.io/r/sub)/[^)\s` + "`" + `]+`)

// linkedFiles maps every subscription link in page to the repository path
// it serves and fails when one of them does not exist under root.
func checkLinks(t *testing.T, root, page string) map[string]bool {
	t.Helper()
	paths := map[string]bool{}
	for _, link := range linkPattern.FindAllString(page, -1) {
		var rel string
		switch {
		case strings.HasPrefix(link, "https://raw.githubusercontent.com/o/r/main/"):
			rel = strings.TrimPrefix(link, "https://raw.githubusercontent.com/o/r/main/")
		case strings.HasPrefix(link, "https://cdn.jsdelivr.net/gh/o/r@main/"):
			rel = strings.TrimPrefix(link, "https://cdn.jsdelivr.net/gh/o/r@main/")
		default: // the Pages site mirrors output/<rel> as sub/<rel>
			rel = "output/" + strings.TrimPrefix(link, "https://o.github.io/r/sub/")
		}
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || info.IsDir() || info.Size() == 0 {
			t.Errorf("link %s points to %s, which was not written", link, rel)
		}
		paths[rel] = true
	}
	if len(paths) == 0 {
		t.Fatal("no links found")
	}
	return paths
}

func TestRenderListsEveryExistingFileAndOnlyThose(t *testing.T) {
	root := fixture(t)
	summary := quality.Summary{Engine: "xray", Outputs: quality.OutputStats{Working: 4, WorkingByCountry: map[string]int{"DE": 2, "US": 1}}, Channels: []quality.ChannelScore{{Name: "good_chan", Working: 30}}}
	providers := []domain.ProviderResult{
		{SourceURL: "https://t.me/s/a", SourceKind: domain.SourceTelegram, Accepted: 10},
		{SourceURL: "https://example.com/sub", SourceKind: domain.SourceSubscription, Error: "timeout"},
	}
	at := time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC)
	page := Render(Input{Root: root, GeneratedAt: at, Repository: "o/r", Branch: "main", Quality: summary, Providers: providers, Discovery: &Discovery{NewCandidates: 4}})
	paths := checkLinks(t, root, page)
	for _, want := range []string{
		"output/best/best_50_base64.txt", "output/best/best_200_base64.txt", "output/best/low_ping_base64.txt",
		"output/ai/configs_base64.txt", "output/residential/configs_base64.txt", "output/cdn_clean/configs_base64.txt",
		"output/cdn_clean/ips.txt", "output/working/all_base64.txt", "output/clash/best.yaml", "output/singbox/best.json",
		"output/working/countries/DE_base64.txt", "output/working/countries/US_base64.txt", "output/residential/countries/DE_base64.txt",
		"output/working/protocols/vless_base64.txt", "output/working/protocols/ss_base64.txt", "output/temporary/telegram_all.txt",
	} {
		if !paths[want] {
			t.Errorf("page does not link %s", want)
		}
	}
	for _, missing := range []string{"output/clean_ip/clean_configs_base64.txt", "output/residential/countries/US_base64.txt"} {
		if strings.Contains(page, missing) {
			t.Errorf("page links %s, which does not exist", missing)
		}
	}
	for _, want := range []string{
		"dir=\"rtl\"", "۶ دی ۱۴۰۵", "2026-12-27 01:30", "2026-12-26 22:00 UTC", // Jalali + Gregorian Tehran + UTC
		"<details>", "vless://a#top1", "good_chan", "https://example.com/sub", "English (short)",
		"[quality.md](quality.md)", "https://o.github.io/r/sub/best/best_50_base64.txt",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page is missing %q", want)
		}
	}
	if got := engineName("xray (/tmp/x/xray) + native fallback + sing-box for hysteria2/tuic"); got != "xray + native fallback + sing-box for hysteria2/tuic" {
		t.Errorf("engineName = %q", got)
	}
	if strings.Contains(page, "collector_stats.md") {
		t.Error("a report that does not exist must not be linked")
	}
}

func TestRenderWithoutOutputs(t *testing.T) {
	root := t.TempDir()
	page := Render(Input{Root: root, GeneratedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), Repository: "o/r"})
	if linkPattern.MatchString(page) {
		t.Fatal("no file exists, so no link may be listed")
	}
	if !strings.Contains(page, "هنوز هیچ فایل") {
		t.Fatal("an empty run must say links come later")
	}
	path := filepath.Join(root, "reports", "README.md")
	if err := Write(path, Input{Root: root}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestReadmeBlock(t *testing.T) {
	root := fixture(t)
	at := time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC)
	readme := "# title\n\nintro\n\n" + ReadmeStart + "\nold https://raw.githubusercontent.com/o/r/main/output/clean_ip/clean_configs_base64.txt\n" + ReadmeEnd + "\n\nfooter\n"
	path := filepath.Join(root, "README.md")
	write(t, root, "README.md", readme)
	in := Input{Root: root, GeneratedAt: at, Repository: "o/r", Branch: "main"}
	if err := UpdateReadme(path, in); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(path)
	doc := string(content)
	if !strings.HasPrefix(doc, "# title\n\nintro\n\n"+ReadmeStart) || !strings.HasSuffix(doc, ReadmeEnd+"\n\nfooter\n") {
		t.Fatalf("text outside the markers changed:\n%s", doc)
	}
	if strings.Contains(doc, "clean_ip") {
		t.Fatal("the old block must be replaced")
	}
	paths := checkLinks(t, root, doc)
	for _, want := range []string{"output/best/best_50_base64.txt", "output/working/countries/DE_base64.txt", "output/working/protocols/vless_base64.txt", "output/cdn_clean/ips.txt", "output/singbox/best.json"} {
		if !paths[want] {
			t.Errorf("README block does not link %s", want)
		}
	}
	// Idempotent: a second run with the same files leaves it unchanged.
	if err := UpdateReadme(path, in); err != nil {
		t.Fatal(err)
	}
	again, _ := os.ReadFile(path)
	if string(again) != doc {
		t.Fatal("second update changed the README")
	}
	if _, err := ReplaceBlock("no markers", "x"); err != ErrNoMarkers {
		t.Fatalf("want ErrNoMarkers, got %v", err)
	}
}

// TestRepositoryReadme keeps the real README in shape: it has the markers,
// and no subscription link outside the generated block (a static link would
// go dead whenever a file is not produced).
func TestRepositoryReadme(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(content)
	start, end := strings.Index(doc, ReadmeStart), strings.Index(doc, ReadmeEnd)
	if start < 0 || end < start {
		t.Fatal("README.md must contain the generated link block markers")
	}
	outside := doc[:start] + doc[end:]
	static := regexp.MustCompile(`https://(raw\.githubusercontent\.com|cdn\.jsdelivr\.net/gh|[a-z0-9-]+\.github\.io)/[^\s)]*output/[^\s)` + "`" + `]+|github\.io/[^\s)]+/sub/[^\s)<` + "`" + `]+`)
	if m := static.FindString(outside); m != "" {
		t.Fatalf("README.md links %s outside the generated block", m)
	}
}
