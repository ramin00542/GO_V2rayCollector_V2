package site

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, "output", filepath.FromSlash(rel))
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
	write(t, root, rel+".txt", plain+"\n")
	write(t, root, rel+"_base64.txt", base64.StdEncoding.EncodeToString([]byte(plain))+"\n")
}

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	subscription(t, root, "best/best_50", "vless://a", "vless://b", "trojan://c")
	subscription(t, root, "best/best_200", "vless://a", "vless://b", "trojan://c", "ss://d")
	subscription(t, root, "best/low_ping", "vless://a")
	subscription(t, root, "working/all", "vless://a", "vless://b", "trojan://c", "ss://d")
	subscription(t, root, "working/countries/DE", "vless://a", "vless://b")
	subscription(t, root, "working/countries/XX", "ss://d")
	subscription(t, root, "working/protocols/vless", "vless://a", "vless://b")
	subscription(t, root, "residential/configs", "vless://a")
	subscription(t, root, "residential/countries/DE", "vless://a")
	subscription(t, root, "ai/configs", "vless://b")
	subscription(t, root, "cdn_clean/configs", "vless://cf1", "vless://cf2")
	write(t, root, "cdn_clean/ips.txt", "104.16.0.1\n104.16.0.2\n")
	write(t, root, "cdn_clean/ips.json", `{"generated_at":"2026-12-26T23:09:00Z","ips":[{"ip":"104.16.0.1","latency_ms":12},{"ip":"104.16.0.2","latency_ms":30}]}`)
	write(t, root, "residential/ips.json", `{"generated_at":"2026-12-26T22:00:00Z","ips":[]}`)
	write(t, root, "clash/best.yaml", "mixed-port: 7890\n\nproxies:\n  - {\"name\":\"a\"}\n  - {\"name\":\"b\"}\n\nproxy-groups:\n  - name: \"x\"\n")
	write(t, root, "singbox/best.json", `{"outbounds":[{"type":"selector"},{"type":"vless","server":"1.2.3.4"},{"type":"direct"}]}`)
	write(t, root, "temporary/telegram_all.txt", "vless://a\nvless://b\n")
	return root
}

func TestBuild(t *testing.T) {
	root := fixture(t)
	out := filepath.Join(t.TempDir(), "site")
	result, err := Build(Options{Root: root, OutDir: out, Repository: "Owner/Repo", Branch: "main", Now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	// best_50, best_200, all, low_ping, residential, ai, cdn configs+ips,
	// clash, singbox, DE + DE residential, XX, vless, telegram_all.
	if result.Links != 15 || result.Files != 15 {
		t.Fatalf("unexpected result %+v", result)
	}
	if want := time.Date(2026, 12, 26, 23, 9, 0, 0, time.UTC); !result.Updated.Equal(want) {
		t.Fatalf("updated must come from the newest generated_at, got %s", result.Updated)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, tag := range []string{"section", "article", "div", "details", "table", "script", "style"} {
		if open, closed := strings.Count(text, "<"+tag+">")+strings.Count(text, "<"+tag+" "), strings.Count(text, "</"+tag+">"); open != closed {
			t.Fatalf("<%s> opened %d times, closed %d times", tag, open, closed)
		}
	}
	for _, want := range []string{
		`<html lang="fa" dir="rtl">`,
		"https://raw.githubusercontent.com/Owner/Repo/main/output/best/best_50_base64.txt",
		"https://cdn.jsdelivr.net/gh/Owner/Repo@main/output/best/best_50_base64.txt",
		"https://owner.github.io/Repo/sub/best/best_50_base64.txt",
		"۵۰ کانفیگ برتر", "۲۰۰ کانفیگ برتر",
		"<b>۳</b> کانفیگ",                      // best_50 count from the plain sibling
		"آلمان (DE)", "آلمان (DE) — فقط خانگی", // countries in Persian with ISO code, no flag emoji
		"XX",                          // unknown code falls back to the code
		"104.16.0.1", "۱۲ میلی‌ثانیه", // clean-IP table
		"اپراتور", // ISP note on the Cloudflare section
		"۶ دی ۱۴۰۵، ساعت ۰۲:۳۹ به وقت تهران", // 2026-12-26 23:09 UTC in Tehran
		`id="filter"`, `data-copy=`, `src="qr/best-best-50-base64-raw.svg"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("page misses %q", want)
		}
	}
	// Section order follows the need: best first, untested last.
	if strings.Index(text, `id="best"`) > strings.Index(text, `id="cdn-clean"`) || strings.Index(text, `id="cdn-clean"`) > strings.Index(text, `id="untested"`) {
		t.Fatal("sections are out of order")
	}
	// Counts for client profiles.
	for _, want := range []string{"Clash Meta / Mihomo / Clash Verge", "<b>۲</b> کانفیگ", "sing-box / Hiddify / NekoBox", "<b>۱</b> کانفیگ"} {
		if !strings.Contains(text, want) {
			t.Errorf("profile count missing: %q", want)
		}
	}
	// Mirrored subscription files are byte-identical.
	original, _ := os.ReadFile(filepath.Join(root, "output", "best", "best_50_base64.txt"))
	mirror, err := os.ReadFile(filepath.Join(out, "sub", "best", "best_50_base64.txt"))
	if err != nil || string(mirror) != string(original) {
		t.Fatalf("mirror differs: %v", err)
	}
	svg, err := os.ReadFile(filepath.Join(out, "qr", "best-best-50-base64-pages.svg"))
	if err != nil || !strings.HasPrefix(string(svg), "<svg") {
		t.Fatalf("qr svg: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, ".nojekyll")); err != nil {
		t.Fatal(err)
	}
	// A rebuild replaces the directory (no stale files).
	if err := os.Remove(filepath.Join(root, "output", "ai", "configs_base64.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "Owner/Repo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "sub", "ai", "configs_base64.txt")); !os.IsNotExist(err) {
		t.Fatal("stale mirror left behind")
	}
}

func TestBuildWithoutOutputs(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "site")
	now := time.Date(2026, 3, 20, 20, 30, 0, 0, time.UTC) // Nowruz 1405 starts at midnight Tehran
	result, err := Build(Options{Root: root, OutDir: out, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(out, "index.html"))
	if result.Links != 0 || !strings.Contains(string(page), "هنوز خروجی‌ای ساخته نشده") || !strings.Contains(string(page), "۱ فروردین ۱۴۰۵، ساعت ۰۰:۰۰") {
		t.Fatalf("empty build: %+v\n%s", result, page)
	}
	if !strings.Contains(string(page), "github.com/"+DefaultRepository) {
		t.Fatal("default repository missing")
	}
}

func TestBuildRefusesDangerousOutDir(t *testing.T) {
	root := t.TempDir()
	for _, out := range []string{root, "/", "."} {
		if _, err := Build(Options{Root: root, OutDir: out}); err == nil {
			t.Fatalf("out dir %q must be refused", out)
		}
	}
}

func TestJalali(t *testing.T) {
	for _, c := range []struct{ gy, gm, gd, jy, jm, jd int }{
		{2026, 12, 27, 1405, 10, 6},
		{2026, 3, 21, 1405, 1, 1},
		{2025, 3, 20, 1403, 12, 30},
		{2024, 3, 20, 1403, 1, 1},
		{1979, 2, 11, 1357, 11, 22},
	} {
		if jy, jm, jd := Jalali(c.gy, c.gm, c.gd); jy != c.jy || jm != c.jm || jd != c.jd {
			t.Errorf("%d-%d-%d: got %d/%d/%d, want %d/%d/%d", c.gy, c.gm, c.gd, jy, jm, jd, c.jy, c.jm, c.jd)
		}
	}
}

func TestPagesURL(t *testing.T) {
	if got := PagesURL("ramin00542/v2ray-configs"); got != "https://ramin00542.github.io/v2ray-configs/" {
		t.Fatal(got)
	}
}

// TestSiteLinksUsePublicRepository: the site's raw / jsDelivr / Pages links
// and its repository link must point at the public configs repository, even
// when GITHUB_REPOSITORY names the private source repository.
func TestSiteLinksUsePublicRepository(t *testing.T) {
	t.Setenv("GITHUB_REPOSITORY", "ramin00542/GO_V2rayCollector_V2")
	t.Setenv("PUBLIC_REPO", "")
	t.Setenv("PUBLIC_BRANCH", "")
	t.Setenv("PUBLIC_PAGES_URL", "")
	root := fixture(t)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if strings.Contains(html, "GO_V2rayCollector_V2") {
		t.Fatal("the site links the private source repository")
	}
	for _, want := range []string{
		"https://raw.githubusercontent.com/ramin00542/v2ray-configs/main/output/best/best_50_base64.txt",
		"https://ramin00542.github.io/v2ray-configs/sub/best/best_50_base64.txt",
		"https://github.com/ramin00542/v2ray-configs",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("site is missing %s", want)
		}
	}
	for _, section := range Catalog(Options{Root: root}) {
		for _, l := range section.Links {
			for _, url := range []string{l.Raw, l.JSDelivr, l.Pages} {
				if strings.Contains(url, "GO_V2rayCollector_V2") {
					t.Errorf("catalog link %s points to the private repository", url)
				}
			}
		}
	}
}

func TestMapAndClosedSections(t *testing.T) {
	root := fixture(t)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "Owner/Repo", Branch: "main"}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)

	// Every section, the map and the first one included, starts closed.
	if got := strings.Count(text, `<details class="sec" open>`); got != 0 {
		t.Fatalf("open sections = %d, want none", got)
	}
	if got := strings.Count(text, `<details class="sec">`); got < 5 {
		t.Fatalf("closed sections = %d, want the map and the rest", got)
	}
	// The choropleth colours DE (has configs) and links it to its
	// subscription row; countries without configs stay neutral and the
	// unknown XX code is not drawn.
	for _, want := range []string{`id="map"`, "نقشه‌ی کانفیگ‌های سالم", `class="map-country has b2"`, `class="map-country none"`, "آلمان (DE): ۲ کانفیگ"} {
		if !strings.Contains(text, want) {
			t.Errorf("map misses %q", want)
		}
	}
	// On mobile the filter chips and section nav collapse behind one
	// compact row; the panel and its toggle must both be present.
	for _, want := range []string{`id="tools-toggle"`, `id="tools-panel"`, `id="active-filter"`, ".tools{display:none"} {
		if !strings.Contains(text, want) {
			t.Errorf("mobile filter panel misses %q", want)
		}
	}
	if strings.Contains(text, "(XX):") {
		t.Error("unknown country XX must not be drawn on the map")
	}
	all, withConfigs := mapCountries(Catalog(Options{Root: root, Repository: "Owner/Repo", Branch: "main"}))
	if len(all) < 200 {
		t.Fatalf("map shapes = %d, want the whole world", len(all))
	}
	if len(withConfigs) != 1 || withConfigs[0].Code != "DE" || withConfigs[0].Count != 2 {
		t.Fatalf("coloured countries = %+v, want only DE with 2", withConfigs)
	}
	if withConfigs[0].Bin != 2 || withConfigs[0].Path == "" {
		t.Fatalf("DE bin/path = %v/%q", withConfigs[0].Bin, withConfigs[0].Path)
	}
	for count, want := range map[int]int{0: 0, 1: 1, 9: 2, 10: 3, 49: 3, 50: 4, 199: 4, 200: 5, 900: 5} {
		if got := mapBin(count); got != want {
			t.Errorf("mapBin(%d) = %d, want %d", count, got, want)
		}
	}
}

// TestWorldMapFraming guards the projection: resolving the source map's
// relative path commands as absolute once scattered North America to the
// top of the frame. Continents must sit in their conventional places
// inside the 1010x666 viewBox.
func TestWorldMapFraming(t *testing.T) {
	bounds := func(code string) (minX, maxX, minY, maxY float64) {
		t.Helper()
		path, ok := worldPaths[code]
		if !ok {
			t.Fatalf("no outline for %s", code)
		}
		fields := strings.FieldsFunc(path, func(r rune) bool {
			return r == 'M' || r == 'L' || r == 'Z' || r == ' '
		})
		minX, minY = 1e9, 1e9
		for i := 0; i+1 < len(fields); i += 2 {
			var x, y float64
			if _, err := fmt.Sscanf(fields[i], "%g", &x); err != nil {
				t.Fatalf("%s: bad x %q", code, fields[i])
			}
			if _, err := fmt.Sscanf(fields[i+1], "%g", &y); err != nil {
				t.Fatalf("%s: bad y %q", code, fields[i+1])
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
		return minX, maxX, minY, maxY
	}
	if _, maxX, minY, _ := bounds("US"); maxX > 320 || minY < 100 {
		t.Errorf("US bounds maxX=%.0f minY=%.0f, want left and below Canada", maxX, minY)
	}
	if minX, _, _, maxY := bounds("BR"); minX < 200 || maxY < 500 {
		t.Errorf("BR bounds minX=%.0f maxY=%.0f, want lower-left", minX, maxY)
	}
	if minX, maxX, _, _ := bounds("DE"); minX < 450 || maxX > 580 {
		t.Errorf("DE bounds %.0f..%.0f, want centre", minX, maxX)
	}
	if minX, _, _, _ := bounds("AU"); minX < 700 {
		t.Errorf("AU minX=%.0f, want right", minX)
	}
	for code := range worldPaths {
		minX, maxX, minY, maxY := bounds(code)
		if minX < -5 || maxX > 1015 || minY < -5 || maxY > 671 {
			t.Errorf("%s escapes the frame: %.0f..%.0f x %.0f..%.0f", code, minX, maxX, minY, maxY)
		}
	}
}

func TestTopConfigsTable(t *testing.T) {
	root := fixture(t)
	write(t, root, "best/top.json", `{"generated_at":"2026-12-27T20:00:00Z","configs":[{"link":"vless://top1","country":"DE","protocol":"vless","latency_ms":42,"score":0.9},{"link":"trojan://top2","country":"NL","protocol":"trojan","latency_ms":87,"score":0.8}]}`)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "Owner/Repo", Branch: "main"}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, want := range []string{`id="top"`, "برترین کانفیگ‌ها با پینگ", "آلمان (DE)", "۴۲ میلی‌ثانیه", `data-copy="vless://top1"`, "سرعت دانلود اندازه‌گیری نمی‌شود", `id="map-zoom-in"`, `id="map-viewport"`} {
		if !strings.Contains(text, want) {
			t.Errorf("page misses %q", want)
		}
	}
	if strings.Count(text, `<details class="sec" open>`) != 0 {
		t.Error("top section must start closed like the rest")
	}
}

// The static page refreshes itself from the public repository and is
// honest about stale data: live summary fetch, a stale banner that
// only shows past the 2.5-hour threshold, and the hourly cycle.
func TestLiveRefreshAndStaleBanner(t *testing.T) {
	root := fixture(t)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "Owner/Repo", Branch: "main"}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, want := range []string{
		`id="stale-banner"`, "انتشار موقتاً متوقف است",
		`id="stat-working"`, `id="stat-countries"`, `id="stat-protocols"`,
		"https://raw.githubusercontent.com/Owner/Repo/main/output/",
		"liveJSON('index.json')", "liveJSON('best/top.json')",
		"liveJSON('mtproto/proxies.json')",
		"staleAfter=150*60*1000", "cycle=60*60*1000", "هر ساعت",
		"classList.toggle('show',stale)", "setInterval(refreshLive,10*60*1000)",
		".catch(function(){})", // failed fetch keeps built-in data silently
	} {
		if !strings.Contains(text, want) {
			t.Errorf("page misses %q", want)
		}
	}
	if strings.Contains(text, "۲۰ دقیقه") || strings.Contains(text, "هر ۸ ساعت") {
		t.Error("page still mentions an old cycle")
	}
	// The banner starts hidden; only the stale check may show it.
	if strings.Contains(text, `class="stale show"`) {
		t.Error("stale banner must start hidden")
	}
}

// A stale top.json whose rows are one farm (same /24, one shared
// password) must render as distinct rows only, never backfilled with
// the duplicates; the live-refresh script carries the same guard.
func TestReadTopConfigsHidesFarmDuplicates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "top.json")
	doc := `{"configs":[` +
		`{"link":"ss://YWVzLTI1Ni1nY206cGFzcw==@173.232.182.108:19999#a","country":"US","protocol":"ss","latency_ms":63},` +
		`{"link":"ss://YWVzLTI1Ni1nY206cGFzcw==@173.232.182.162:19999#b","country":"US","protocol":"ss","latency_ms":64},` +
		`{"link":"ss://YWVzLTI1Ni1nY206cGFzcw==@216.106.178.169:19999#c","country":"US","protocol":"ss","latency_ms":91},` +
		`{"link":"vless://652c1a22-1b2a-42f0-8b01-16de5ca99da3@198.51.100.7:443?security=reality&sni=www.microsoft.com&pbk=K#d","country":"DE","protocol":"vless","latency_ms":90}` +
		`]}`
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	got := readTopConfigs(path, 20)
	if len(got) != 2 {
		t.Fatalf("readTopConfigs = %d rows, want 2 distinct options: %+v", len(got), got)
	}
	if !strings.Contains(pageHTML, "distinctTop(top.configs,20)") {
		t.Error("live refresh does not de-duplicate the top table")
	}
}

// The Telegram proxy table caps one /24 at two rows and backfills.
func TestReadMTProxiesCapsSubnet(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "proxies.json")
	doc := `{"proxies":[` +
		`{"server":"85.133.219.1","port":8443,"link":"https://t.me/proxy?server=85.133.219.1","latency_ms":250},` +
		`{"server":"85.133.219.2","port":8443,"link":"https://t.me/proxy?server=85.133.219.2","latency_ms":251},` +
		`{"server":"85.133.219.3","port":8443,"link":"https://t.me/proxy?server=85.133.219.3","latency_ms":252},` +
		`{"server":"62.60.190.5","port":2020,"link":"https://t.me/proxy?server=62.60.190.5","latency_ms":253}` +
		`]}`
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	got, total := readMTProxies(path, 30)
	if total != 4 || len(got) != 3 || got[2].Server != "62.60.190.5" {
		t.Fatalf("readMTProxies = %+v, want two from the /24 plus the backfill", got)
	}
}

// Chips show Persian in the search box, tables carry subset labels,
// the guide appears once and counts use the right unit.
func TestPageLabelsAndChips(t *testing.T) {
	for _, want := range []string{
		`data-query="کشورها" data-match="country"`,
		`id="result-count"`,
		"مرتب‌سازی: پیش‌فرض",
		"پروکسی برتر از",
		"آی‌پی برتر از",
		"سرور و انتقال",
		"endpointLabel(cfg.link)",
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("page template lacks %q", want)
		}
	}
	if strings.Contains(pageHTML, "چطور استفاده کنم؟") {
		t.Error("duplicate guide card is still on the page")
	}
	if strings.Contains(pageHTML, `data-query="country"`) {
		t.Error("country chip still puts English in the search box")
	}
}
