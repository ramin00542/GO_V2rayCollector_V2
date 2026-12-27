// Package userreport writes the user-facing link pages: reports/README.md
// (a complete Persian RTL page with every subscription link) and the link
// block between the markers in the root README.md. Both are built from the
// files that really exist under output/ (site.Catalog), so they never list a
// dead link.
package userreport

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/site"
)

// DefaultRepository is used when GITHUB_REPOSITORY is not set.
const DefaultRepository = "ramin00542/GO_V2rayCollector_V2"

// Markers delimit the generated block in the root README.md.
const (
	ReadmeStart = "<!-- LINKS:START -->"
	ReadmeEnd   = "<!-- LINKS:END -->"
)

// sampleCount is how many top configs a section shows in its <details>.
const sampleCount = 3

// Discovery is the discovery part of the run, already summarized.
type Discovery struct {
	NewCandidates    int
	ChannelsChecked  int
	SourcesChecked   int
	ChannelsPromoted []string
	SourcesPromoted  []string
	CodeSearchNote   string
}

// Input is everything the pages show.
type Input struct {
	Root        string // project root containing output/
	GeneratedAt time.Time
	Repository  string // owner/name
	Branch      string
	PagesURL    string // derived from Repository when empty
	Quality     quality.Summary
	Providers   []domain.ProviderResult // nil when collection did not run
	Discovery   *Discovery
}

func (in Input) normalized() Input {
	if in.Root == "" {
		in.Root = "."
	}
	if in.Repository == "" {
		in.Repository = DefaultRepository
	}
	if in.Branch == "" {
		in.Branch = "main"
	}
	if in.PagesURL == "" {
		in.PagesURL = site.PagesURL(in.Repository)
	}
	if !strings.HasSuffix(in.PagesURL, "/") {
		in.PagesURL += "/"
	}
	if in.GeneratedAt.IsZero() {
		in.GeneratedAt = time.Now()
	}
	return in
}

// Sections returns the link catalog for in: only files that exist.
func Sections(in Input) []site.Section {
	in = in.normalized()
	return site.Catalog(site.Options{Root: in.Root, Repository: in.Repository, Branch: in.Branch, PagesURL: in.PagesURL, Now: in.GeneratedAt})
}

// TehranTime formats t in Asia/Tehran (Gregorian), falling back to the
// fixed +03:30 offset when the zone database is missing.
func TehranTime(t time.Time) string {
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		location = time.FixedZone("IRST", 3*3600+1800)
	}
	return t.In(location).Format("2006-01-02 15:04")
}

// updatedLine is "Jalali (Persian digits) — Gregorian Tehran — UTC".
func updatedLine(t time.Time) string {
	return fmt.Sprintf("%s — `%s` (تهران) — `%s UTC`", site.FormatTehran(t), TehranTime(t), t.UTC().Format("2006-01-02 15:04"))
}

// Write renders reports/README.md to path.
func Write(path string, in Input) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return writeIfChanged(path, []byte(Render(in)))
}

func writeIfChanged(path string, content []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, content) {
		return nil
	}
	return os.WriteFile(path, content, 0644)
}

func count(n int) string {
	if n < 0 {
		return "—"
	}
	return site.Digits(fmt.Sprint(n))
}

func mirrors(l site.Link) string {
	return fmt.Sprintf("[raw](%s) | [jsDelivr](%s) | [Pages](%s)", l.Raw, l.JSDelivr, l.Pages)
}

// isProfile reports whether the link is a Clash / sing-box profile or an
// IP list rather than a subscription of configs.
func isProfile(l site.Link) bool {
	return !strings.HasSuffix(l.Path, "_base64.txt") && !strings.HasSuffix(l.Path, "_all.txt")
}

// samples returns the first n configs of a link's plain list.
func samples(root string, l site.Link, n int) []string {
	if isProfile(l) {
		return nil
	}
	plain := strings.TrimSuffix(l.Path, "_base64.txt") + ".txt"
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(plain)))
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		// A backtick would end the code fence; such a line is skipped.
		if line == "" || strings.Contains(line, "`") {
			continue
		}
		out = append(out, line)
		if len(out) == n {
			break
		}
	}
	return out
}

// Render builds reports/README.md.
func Render(in Input) string {
	in = in.normalized()
	sections := Sections(in)
	s := in.Quality
	o := s.Outputs
	var b strings.Builder
	w := func(format string, args ...any) { b.WriteString(fmt.Sprintf(format, args...)) }

	w("<div dir=\"rtl\">\n\n")
	w("# 🚀 همه‌ی لینک‌های اشتراک\n\n")
	w("**آخرین به‌روزرسانی:** %s\n\n", updatedLine(in.GeneratedAt))
	w("این صفحه هر بار که ربات اجرا می‌شود (هر ۲۰ دقیقه) از نو ساخته می‌شود و **فقط فایل‌هایی را نشان می‌دهد که در همین اجرا واقعاً ساخته شده‌اند**. یکی از لینک‌ها را کپی کنید و در برنامه‌تان (v2rayNG، Hiddify، NekoBox، Streisand، v2rayN، Clash یا sing-box) به‌عنوان «اشتراک / Subscription» اضافه کنید.\n\n")
	w("هر لینک سه نشانی دارد: **raw** (گیت‌هاب)، **jsDelivr** (اگر گیت‌هاب باز نشد) و **Pages** (صفحه‌ی [GitHub Pages](%s)).\n\n", in.PagesURL)

	if len(sections) == 0 {
		w("> ⏳ هنوز هیچ فایل خروجی‌ای ساخته نشده است. بعد از اولین اجرای موفق ورک‌فلو «Collect» لینک‌ها این‌جا ظاهر می‌شوند.\n\n")
	} else {
		first := sections[0].Links[0]
		w("**پیشنهاد اول:** «%s» (%s کانفیگ)\n\n```\n%s\n```\n\n", first.Title, count(first.Count), first.Raw)
	}

	if s.Engine != "" {
		w("| 📊 وضعیت این اجرا | تعداد |\n|---|---:|\n")
		w("| کانفیگ‌های سالم (تست واقعی) | %s |\n", count(o.Working))
		w("| آی‌پی خانگی تمیز (residential) | %s |\n", count(o.Residential))
		w("| مناسب هوش مصنوعی (ai_ok) | %s |\n", count(o.AIOK))
		w("| کشورها | %s |\n", count(len(o.WorkingByCountry)))
		w("| تست‌شده در این اجرا | %s |\n", count(s.Tests.Tested))
		w("| موتور تست | `%s` |\n\n", engineName(s.Engine))
	}

	if len(sections) > 0 {
		w("**فهرست:** ")
		parts := make([]string, 0, len(sections))
		for _, section := range sections {
			parts = append(parts, fmt.Sprintf("[%s %s](#%s)", section.Icon, section.Title, anchor(section)))
		}
		w("%s\n\n", strings.Join(parts, " · "))
	}

	for _, section := range sections {
		w("<a id=\"%s\"></a>\n\n## %s %s\n\n", anchor(section), section.Icon, section.Title)
		if section.Intro != "" {
			w("%s\n\n", section.Intro)
		}
		w("| لیست | تعداد | raw | jsDelivr | Pages |\n|---|---:|---|---|---|\n")
		for _, l := range section.Links {
			w("| %s | %s | %s |\n", l.Title, count(l.Count), mirrors(l))
		}
		w("\n")
		for _, l := range section.Links {
			if section.ID == "countries" {
				break // one country's sample says little
			}
			if lines := samples(in.Root, l, sampleCount); len(lines) > 0 {
				w("<details>\n<summary>نمونه‌ی %s کانفیگ اول «%s»</summary>\n\n```\n%s\n```\n\n</details>\n\n", site.Digits(fmt.Sprint(len(lines))), l.Title, strings.Join(lines, "\n"))
				break
			}
		}
	}

	w("## 🩺 سلامت منابع\n\n")
	writeSourceHealth(&b, in)

	w("## ❓ راهنمای سریع\n\n")
	w("1. لینک را کپی کنید.\n")
	w("2. **v2rayNG:** منوی ☰ ← «گروه اشتراک» ← ➕ ← لینک را بچسبانید ← ذخیره ← «به‌روزرسانی اشتراک».\n")
	w("3. **Hiddify / NekoBox / Streisand / v2rayN:** دکمه‌ی ➕ ← «افزودن از کلیپ‌بورد».\n")
	w("4. **Clash / sing-box:** لینک `best.yaml` یا `best.json` را به‌عنوان پروفایل (نه اشتراک v2ray) اضافه کنید.\n")
	w("5. اگر `raw.githubusercontent.com` باز نشد، لینک **jsDelivr** یا **Pages** را امتحان کنید.\n\n")
	w("> ⚠️ همه‌ی تست‌ها روی سرورهای گیت‌هاب **خارج از ایران** انجام می‌شود؛ نتیجه داخل ایران (به‌خاطر فیلترینگ) ممکن است فرق کند. همه‌ی کانفیگ‌ها از منابع عمومی جمع‌آوری شده‌اند.\n\n")
	w("</div>\n\n---\n\n")

	w("## English (short)\n\n")
	w("Updated `%s UTC`. Every link below points to a file written by this run. Copy one into v2rayNG / Hiddify / NekoBox / Clash / sing-box as a subscription.\n\n", in.GeneratedAt.UTC().Format("2006-01-02 15:04"))
	if len(sections) == 0 {
		w("No output files yet; links appear after the first successful Collect run.\n\n")
	} else {
		w("| File | Configs | Links |\n|---|---:|---|\n")
		for _, section := range sections {
			if section.ID == "countries" || section.ID == "protocols" {
				continue
			}
			for _, l := range section.Links {
				w("| `%s` | %s | [raw](%s) · [jsDelivr](%s) · [Pages](%s) |\n", l.Path, plainCount(l.Count), l.Raw, l.JSDelivr, l.Pages)
			}
		}
		w("\nPer-country and per-protocol links are in the Persian sections above.\n\n")
	}
	w("Tests run from GitHub Actions servers outside Iran; results inside Iran may differ. Public sources only.\n")
	return b.String()
}

// engineName drops the local binary paths ("xray (/tmp/x/xray) + ...").
func engineName(engine string) string {
	for {
		open := strings.Index(engine, " (")
		if open < 0 {
			return engine
		}
		end := strings.Index(engine[open:], ")")
		if end < 0 {
			return engine
		}
		engine = engine[:open] + engine[open+end+1:]
	}
}

func plainCount(n int) string {
	if n < 0 {
		return "—"
	}
	return fmt.Sprint(n)
}

func anchor(section site.Section) string { return "sec-" + section.ID }

// RenderReadmeBlock builds the generated part of the root README.md (the
// text between the markers, markers excluded).
func RenderReadmeBlock(in Input) string {
	in = in.normalized()
	sections := Sections(in)
	var b strings.Builder
	w := func(format string, args ...any) { b.WriteString(fmt.Sprintf(format, args...)) }
	w("\n<!-- این بخش را دستی ویرایش نکنید: هر اجرای Collect آن را از روی فایل‌های موجود از نو می‌سازد. -->\n\n")
	w("**آخرین به‌روزرسانی:** %s\n\n", updatedLine(in.GeneratedAt))
	if len(sections) == 0 {
		w("> ⏳ هنوز هیچ فایل خروجی‌ای ساخته نشده است؛ بعد از اولین اجرای موفق «Collect» لینک‌ها این‌جا ظاهر می‌شوند.\n\n")
		return b.String()
	}
	first := sections[0].Links[0]
	w("**پیشنهاد اول:** «%s» (%s کانفیگ) — همین را در برنامه‌تان به‌عنوان اشتراک اضافه کنید:\n\n```\n%s\n```\n\n", first.Title, count(first.Count), first.Raw)
	w("| نیاز شما | تعداد | raw | jsDelivr | Pages |\n|---|---:|---|---|---|\n")
	var folded []site.Section
	for _, section := range sections {
		if section.ID == "countries" || section.ID == "protocols" {
			folded = append(folded, section)
			continue
		}
		for _, l := range section.Links {
			w("| %s %s | %s | %s |\n", section.Icon, l.Title, count(l.Count), mirrors(l))
		}
	}
	w("\n")
	for _, section := range folded {
		w("<details>\n<summary>%s %s (%s فایل)</summary>\n\n", section.Icon, section.Title, site.Digits(fmt.Sprint(len(section.Links))))
		w("| لیست | تعداد | raw | jsDelivr | Pages |\n|---|---:|---|---|---|\n")
		for _, l := range section.Links {
			w("| %s | %s | %s |\n", l.Title, count(l.Count), mirrors(l))
		}
		w("\n</details>\n\n")
	}
	w("هر فایل `X_base64.txt` یک نسخه‌ی متنی `X.txt` (هر خط یک لینک) هم دارد. صفحه‌ی کامل با نمونه‌ی کانفیگ‌ها و سلامت منابع: [reports/README.md](reports/README.md)\n\n")
	return b.String()
}

// ErrNoMarkers is returned when README.md has no generated-block markers.
var ErrNoMarkers = errors.New("README.md has no " + ReadmeStart + " / " + ReadmeEnd + " markers")

// ReplaceBlock replaces the text between the markers in doc with block.
func ReplaceBlock(doc, block string) (string, error) {
	start := strings.Index(doc, ReadmeStart)
	end := strings.Index(doc, ReadmeEnd)
	if start < 0 || end < 0 || end < start {
		return doc, ErrNoMarkers
	}
	return doc[:start+len(ReadmeStart)] + block + doc[end:], nil
}

// UpdateReadme rewrites the generated block of the README at path. The file
// is only written when the block changed.
func UpdateReadme(path string, in Input) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	updated, err := ReplaceBlock(string(content), RenderReadmeBlock(in))
	if err != nil {
		return err
	}
	return writeIfChanged(path, []byte(updated))
}

func writeSourceHealth(b *strings.Builder, in Input) {
	w := func(format string, args ...any) { b.WriteString(fmt.Sprintf(format, args...)) }
	if in.Providers != nil {
		type tally struct{ ok, failed, configs int }
		counts := map[domain.SourceKind]*tally{}
		var failures []string
		for _, result := range in.Providers {
			kind := result.SourceKind
			if kind != domain.SourceTelegram {
				kind = domain.SourceSubscription
			}
			if counts[kind] == nil {
				counts[kind] = &tally{}
			}
			if result.Error != "" {
				counts[kind].failed++
				failures = append(failures, result.SourceURL)
				continue
			}
			counts[kind].ok++
			counts[kind].configs += result.Accepted
		}
		w("| منبع | سالم | خطا | کانفیگ دریافتی |\n|---|---:|---:|---:|\n")
		for _, kind := range []domain.SourceKind{domain.SourceTelegram, domain.SourceSubscription} {
			if t := counts[kind]; t != nil {
				label := "کانال‌های تلگرام"
				if kind == domain.SourceSubscription {
					label = "لینک‌های اشتراک"
				}
				w("| %s | %s | %s | %s |\n", label, count(t.ok), count(t.failed), count(t.configs))
			}
		}
		w("\n")
		if len(failures) > 0 {
			sort.Strings(failures)
			if len(failures) > 10 {
				failures = failures[:10]
			}
			w("منابعی که این بار جواب ندادند: `%s`\n\n", strings.Join(failures, "`, `"))
		}
	}
	if len(in.Quality.Channels) > 0 {
		channels := append([]quality.ChannelScore(nil), in.Quality.Channels...)
		sort.SliceStable(channels, func(i, j int) bool {
			if channels[i].Working != channels[j].Working {
				return channels[i].Working > channels[j].Working
			}
			return channels[i].Name < channels[j].Name
		})
		if len(channels) > 10 {
			channels = channels[:10]
		}
		w("**بهترین کانال‌ها** (تعداد کانفیگ سالم): ")
		parts := make([]string, 0, len(channels))
		for _, channel := range channels {
			parts = append(parts, fmt.Sprintf("`%s` (%d)", channel.Name, channel.Working))
		}
		w("%s\n\n", strings.Join(parts, "، "))
	}
	if d := in.Discovery; d != nil {
		w("**کشف خودکار:** %d نامزد جدید، %d کانال و %d لینک بررسی شد؛ ", d.NewCandidates, d.ChannelsChecked, d.SourcesChecked)
		w("%d کانال و %d لینک جدید اضافه شد.", len(d.ChannelsPromoted), len(d.SourcesPromoted))
		if d.CodeSearchNote != "" {
			w(" (جست‌وجوی کد گیت‌هاب: %s)", d.CodeSearchNote)
		}
		w("\n\n")
	}
	var reports []string
	for _, r := range [][2]string{{"quality.md", "گزارش فنی کامل"}, {"collector_stats.md", "آمار اجرا"}, {"channels-health.md", "سلامت کانال‌ها"}, {"sources-health.md", "سلامت اشتراک‌ها"}} {
		if _, err := os.Stat(filepath.Join(in.Root, "reports", r[0])); err == nil {
			reports = append(reports, fmt.Sprintf("%s: [%s](%s)", r[1], r[0], r[0]))
		}
	}
	if len(reports) > 0 {
		w("%s\n\n", strings.Join(reports, " · "))
	}
}
