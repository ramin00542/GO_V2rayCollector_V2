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
		"<details>", "vless://a#top1", "good_chan", domain.SourceID("https://example.com/sub"), "English (short)",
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

func TestRenderPublic(t *testing.T) {
	root := fixture(t)
	write(t, root, "output/index.json", `{"generated_at":"2026-12-26T22:00:00Z","working_configs":4,"countries":2,"working_by_protocol":{"vless":2,"ss":1}}`)
	at := time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC)
	in := Input{Root: root, GeneratedAt: at, Repository: "o/r", Branch: "main", SiteURL: "https://site.example/"}
	page := RenderPublic(in)
	paths := checkLinks(t, root, page)
	for _, want := range []string{"output/best/best_50_base64.txt", "output/working/countries/DE_base64.txt", "output/working/protocols/vless_base64.txt", "output/cdn_clean/ips.txt", "output/singbox/best.json", "output/clash/best.yaml"} {
		if !paths[want] {
			t.Errorf("public README does not link %s", want)
		}
	}
	for _, want := range []string{
		"https://site.example/", "۶ دی ۱۴۰۵", "2026-12-27 01:30", // site, Jalali + Gregorian Tehran
		"[quality.md](reports/quality.md)", "English (short)", "Русский", "کانفیگ‌های سالم (تست واقعی) | ۴",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("public README is missing %q", want)
		}
	}
	if strings.Contains(page, "clean_ip/clean_configs") {
		t.Error("a file that does not exist must not be linked")
	}
	path := filepath.Join(t.TempDir(), "README.md")
	if err := WritePublic(path, in); err != nil {
		t.Fatal(err)
	}
}

// TestLinksNeverPointToThePrivateRepository: the source repository is
// private, so every generated user-facing link must use the public configs
// repository, even when GITHUB_REPOSITORY (set by Actions) names the source.
func TestLinksNeverPointToThePrivateRepository(t *testing.T) {
	t.Setenv("GITHUB_REPOSITORY", "ramin00542/GO_V2rayCollector_V2")
	t.Setenv("GITHUB_REF_NAME", "some/feature")
	t.Setenv("PUBLIC_REPO", "")
	t.Setenv("PUBLIC_BRANCH", "")
	t.Setenv("PUBLIC_PAGES_URL", "")
	root := fixture(t)
	at := time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC)
	for name, page := range map[string]string{
		"reports/README.md": Render(Input{Root: root, GeneratedAt: at}),
		"public README.md":  RenderPublic(Input{Root: root, GeneratedAt: at}),
	} {
		if strings.Contains(page, "20 минут") || strings.Contains(page, "۲۰ دقیقه") {
			t.Errorf("%s still claims a 20-minute refresh", name)
		}
		if strings.Contains(page, "GO_V2rayCollector_V2") {
			t.Errorf("%s links the private source repository", name)
		}
		for _, want := range []string{
			"https://raw.githubusercontent.com/ramin00542/v2ray-configs/main/output/best/best_50_base64.txt",
			"https://cdn.jsdelivr.net/gh/ramin00542/v2ray-configs@main/output/best/best_50_base64.txt",
			"https://ramin00542.github.io/v2ray-configs/sub/best/best_50_base64.txt",
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s is missing the public link %s", name, want)
			}
		}
	}
	t.Setenv("PUBLIC_REPO", "someone/public-configs")
	if page := Render(Input{Root: root, GeneratedAt: at}); !strings.Contains(page, "https://raw.githubusercontent.com/someone/public-configs/main/output/") || !strings.Contains(page, "https://someone.github.io/public-configs/sub/") {
		t.Error("PUBLIC_REPO must select the link repository")
	}
}

// TestRepositoryReadme keeps the source README free of subscription links:
// configs and their links live only in the public configs repository.
func TestRepositoryReadme(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(content)
	if strings.Contains(doc, "LINKS:START") {
		t.Fatal("README.md must not contain a generated link block")
	}
	static := regexp.MustCompile(`https://(raw\.githubusercontent\.com|cdn\.jsdelivr\.net/gh|[a-z0-9-]+\.github\.io)/[^\s)]*output/[^\s)` + "`" + `]+|github\.io/[^\s)]+/sub/[^\s)<` + "`" + `]+`)
	if m := static.FindString(doc); m != "" {
		t.Fatalf("README.md links subscription file %s", m)
	}
	if strings.Contains(doc, "ramin00542.github.io/GO_V2rayCollector_V2") || strings.Contains(doc, "raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2") {
		t.Fatal("README.md points users at the private repository")
	}
}

// The site's section icons are SVG symbol ids ("star", "gauge"); the
// Markdown pages must show a glyph, never the bare id.
func TestHeadingsShowEmojiNotIconIDs(t *testing.T) {
	root := fixture(t)
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	for name, page := range map[string]string{
		"reports/README.md": Render(Input{Root: root, GeneratedAt: at, Repository: "o/r", Branch: "main"}),
		"public README.md":  RenderPublic(Input{Root: root, GeneratedAt: at, Repository: "o/r", Branch: "main"}),
	} {
		leak := regexp.MustCompile(`(## |\[)(star|shield|gauge|lock|package|send|home|cpu|cloud|phone|globe|layers|split) `)
		if m := leak.FindString(page); m != "" {
			t.Errorf("%s: icon id leaked into the page: %q", name, m)
		}
		if !strings.Contains(page, "## ⭐ ") {
			t.Errorf("%s: best section heading has no emoji", name)
		}
	}
	if Emoji("no-such-icon") == "no-such-icon" {
		t.Error("unknown icon id must not be printed")
	}
}

// A failed source is named by its short ID, never by its URL (R-07).
func TestFailedSourcesNeverShowTheirURL(t *testing.T) {
	root := fixture(t)
	source := "https://panel.example.com:2096/sub/FAKEtoken0123456789abcdefFAKE"
	providers := []domain.ProviderResult{
		{SourceURL: source, SourceKind: domain.SourceSubscription, Error: domain.RedactSourceURL("GET "+source+": HTTP 404", source), HTTPStatus: 404},
		{SourceURL: "https://t.me/s/fake_channel", SourceKind: domain.SourceTelegram, Error: "timeout"},
	}
	page := Render(Input{Root: root, GeneratedAt: time.Date(2026, 12, 26, 22, 0, 0, 0, time.UTC), Repository: "o/r", Branch: "main", Providers: providers})
	if strings.Contains(page, "FAKEtoken") || strings.Contains(page, "panel.example.com") {
		t.Fatal("report shows a source URL")
	}
	if !strings.Contains(page, domain.SourceID(source)) || !strings.Contains(page, "fake_channel") {
		t.Fatal("report must name the source by its ID and the channel by its name")
	}
}
