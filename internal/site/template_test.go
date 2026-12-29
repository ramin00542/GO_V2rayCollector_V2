package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"
)

// The signal-station page: status ledger with headline counts derived from
// the published sections, a live 20-minute cycle countdown, quick filter
// chips, count sorting, and no emoji anywhere in the output.
func TestSignalStationPage(t *testing.T) {
	root := fixture(t)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "Owner/Repo", Now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, want := range []string{
		`class="ledger-strip"`,
		"کانفیگ سالم تست‌شده", // working/all has 4 configs in the fixture
		"<span class=\"num\" id=\"stat-working\">۴</span>",
		"کشور", "پروتکل", "لینک اشتراک",
		`id="countdown"`, `id="cycle-fill"`, `id="age"`,
		"تا چرخه‌ی بعدی به‌روزرسانی (تقریبی)",
		`data-query="آی‌پی خانگی" data-match="residential strict"`, `data-query="کشورها" data-match="country"`, `data-query="پروتکل‌ها" data-match="protocol"`,
		`id="sort"`, "مرتب‌سازی: پیش‌فرض", `id="result-count"`,
		`data-count="3"`, // best_50 row carries its count for sorting
		`id="toast"`, "لینک کپی شد",
		"lat-bar", // clean-IP latency bars
		`content="dark light"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("page misses %q", want)
		}
	}
	for _, r := range text {
		if r > 0x1F000 || (r >= 0x2600 && r <= 0x27BF) {
			t.Fatalf("emoji or pictograph %q (U+%04X) in page", r, r)
		}
		if unicode.Is(unicode.So, r) && r > 0x2100 {
			t.Fatalf("symbol %q (U+%04X) in page", r, r)
		}
	}
}

func TestStatsOf(t *testing.T) {
	sections := []Section{
		{Links: []Link{
			{Path: "output/working/all_base64.txt", Count: 1619},
			{Path: "output/working/countries/DE_base64.txt", Count: 10},
			{Path: "output/working/countries/US_base64.txt", Count: 20},
			{Path: "output/residential/countries/DE_base64.txt", Count: 3},
			{Path: "output/working/protocols/vless_base64.txt", Count: 900},
			{Path: "output/working/protocols/trojan_base64.txt", Count: 7},
		}},
	}
	stats := statsOf(sections)
	if stats.Links != 6 || stats.Working != 1619 || stats.Countries != 2 || stats.Protocols != 2 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if empty := statsOf(nil); empty.Working != -1 || empty.Links != 0 {
		t.Fatalf("empty stats %+v", empty)
	}
}
