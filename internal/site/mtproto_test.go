package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMTProxySection(t *testing.T) {
	root := fixture(t)
	write(t, root, "mtproto/proxies.txt", "# comment\nhttps://t.me/proxy?server=p.example.com&port=443&secret=ee\n")
	write(t, root, "mtproto/proxies.json", `{"generated_at":"2026-12-27T00:00:00Z","count":1,"proxies":[{"server":"p.example.com","port":443,"secret":"ee","link":"https://t.me/proxy?server=p.example.com&port=443&secret=ee","latency_ms":42}]}`)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Build(Options{Root: root, OutDir: out, Repository: "Owner/Repo", Branch: "main", Now: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(html)
	for _, want := range []string{"پروکسی تلگرام", "اتصال در تلگرام", "p.example.com:443", `id="mtproto"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	if strings.Contains(page, `<details class="sec" open`) {
		t.Fatal("a section is open by default")
	}
}
