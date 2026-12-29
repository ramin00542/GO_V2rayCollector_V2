package site

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestImportLinks(t *testing.T) {
	sub := "https://o.github.io/r/sub/best/light_base64.txt"
	apps := ImportLinks("best/light_base64.txt", sub, "بسته‌ی سبک")
	got := map[string]string{}
	for _, app := range apps {
		got[app.Label] = string(app.URL)
	}
	if got["Hiddify"] != "hiddify://import/"+sub+"#"+(&url.URL{Fragment: "بسته‌ی سبک"}).EscapedFragment() {
		t.Errorf("Hiddify link = %q", got["Hiddify"])
	}
	if want := "v2rayng://install-sub?url=" + url.QueryEscape(sub) + "&name="; !strings.HasPrefix(got["v2rayNG"], want) {
		t.Errorf("v2rayNG link = %q", got["v2rayNG"])
	}
	if !strings.HasPrefix(got["Streisand"], "streisand://import/"+sub+"#") {
		t.Errorf("Streisand link = %q", got["Streisand"])
	}
	clash := ImportLinks("clash/best.yaml", "https://o.github.io/r/sub/clash/best.yaml", "best")
	if len(clash) == 0 || !strings.HasPrefix(string(clash[0].URL), "clash://install-config?url=https%3A%2F%2Fo.github.io%2Fr%2Fsub%2Fclash%2Fbest.yaml&name=best") {
		t.Errorf("clash links = %v", clash)
	}
	sing := ImportLinks("singbox/best.json", "https://o.github.io/r/sub/singbox/best.json", "best")
	if len(sing) == 0 || string(sing[0].URL) != "sing-box://import-remote-profile?url=https%3A%2F%2Fo.github.io%2Fr%2Fsub%2Fsingbox%2Fbest.json#best" {
		t.Errorf("sing-box links = %v", sing)
	}
	for _, rel := range []string{"cdn_clean/ips.txt", "mtproto/proxies.txt", "temporary/telegram_all.txt"} {
		if apps := ImportLinks(rel, "https://x/"+rel, "n"); apps != nil {
			t.Errorf("%s is not a client subscription but got %v", rel, apps)
		}
	}
}

func TestBuildChunksDeepLinksHeaders(t *testing.T) {
	root := fixture(t)
	subscription(t, root, "working/chunks/sub1", "vless://a", "vless://b")
	subscription(t, root, "working/chunks/sub2", "trojan://c")
	subscription(t, root, "working/chunks/sub10", "ss://d")
	write(t, root, "index.json", `{"generated_at":"2026-12-28T05:25:08Z","working_configs":4}`)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "o/r", Branch: "main", Now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if strings.Contains(html, "ZgotmplZ") {
		t.Fatal("html/template blanked a deep link")
	}
	for _, want := range []string{`href="hiddify://import/https://o.github.io/r/sub/best/best_50_base64.txt#`, `href="v2rayng://install-sub?url=https%3a%2f%2fo.github.io`, `href="clash://install-config?url=`, `href="sing-box://import-remote-profile?url=`, `id="chunks"`, `#i-split`} {
		if !strings.Contains(strings.ToLower(html), strings.ToLower(want)) {
			t.Errorf("page lacks %s", want)
		}
	}
	// Chunks are listed in numeric order (sub2 before sub10).
	if i2, i10 := strings.Index(html, "working/chunks/sub2_base64.txt"), strings.Index(html, "working/chunks/sub10_base64.txt"); i2 < 0 || i10 < 0 || i2 > i10 {
		t.Errorf("chunk order wrong: sub2 at %d, sub10 at %d", i2, i10)
	}
	for _, rel := range []string{"sub/working/chunks/sub1_base64.txt", "sub/index.json", "_headers"} {
		if _, err := os.Stat(filepath.Join(out, rel)); err != nil {
			t.Errorf("%s not written: %v", rel, err)
		}
	}
	headers, _ := os.ReadFile(filepath.Join(out, "_headers"))
	if !strings.HasPrefix(string(headers), "/sub/*\n") || !strings.Contains(string(headers), "profile-update-interval: 1\n") || strings.Contains(string(headers), "subscription-userinfo") {
		t.Errorf("_headers = %q", headers)
	}
	if rules := strings.Count(string(headers), "\n/"); rules > 99 {
		t.Errorf("too many _headers rules for Cloudflare: %d", rules)
	}
}

func TestHeadersFileSkipsUnsafeSiteURL(t *testing.T) {
	if h := HeadersFile("https://a.example/\nX-Evil: 1"); strings.Contains(h, "X-Evil") {
		t.Errorf("header injection: %q", h)
	}
	if h := HeadersFile("https://a.example/"); !strings.Contains(h, "profile-web-page-url: https://a.example/\n") {
		t.Errorf("site url missing: %q", h)
	}
}

func TestAppButtonsOnCountryCardsToo(t *testing.T) {
	root := fixture(t)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "o/r", Branch: "main"}); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(filepath.Join(out, "index.html"))
	if !strings.Contains(string(page), "hiddify://import/https://o.github.io/r/sub/working/countries/") {
		t.Error("country cards lack the one-tap buttons other cards have")
	}
}

func TestImportLinkNamesEncodeSpacesAsPercent20(t *testing.T) {
	for _, app := range ImportLinks("best/light_base64.txt", "https://o/x", "a b") {
		if app.Label == "v2rayNG" && !strings.HasSuffix(string(app.URL), "&name=a%20b") {
			t.Errorf("v2rayNG name = %s", app.URL)
		}
	}
}
