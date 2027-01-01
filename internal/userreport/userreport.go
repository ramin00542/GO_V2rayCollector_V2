// Package userreport writes the user-facing link pages: reports/README.md
// (a complete Persian RTL page with every subscription link) and the README
// of the public configs repository. Both are built from the files that
// really exist under output/ (site.Catalog), so they never list a dead link,
// and every link points at the public repository (site.PublicRepository),
// never at the private source repository.
package userreport

import (
	"bytes"
	"encoding/json"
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

// DefaultRepository is the public configs repository every link points to.
const DefaultRepository = site.DefaultRepository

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
	SiteURL     string // the always-fresh site; site.PublicSiteURL when empty
	Quality     quality.Summary
	Providers   []domain.ProviderResult // nil when collection did not run
	Discovery   *Discovery
}

func (in Input) normalized() Input {
	if in.Root == "" {
		in.Root = "."
	}
	if in.Repository == "" {
		in.Repository = site.PublicRepository()
		if in.PagesURL == "" {
			in.PagesURL = site.PublicPagesURL()
		}
	}
	if in.Branch == "" {
		in.Branch = site.PublicBranch()
	}
	if in.PagesURL == "" {
		in.PagesURL = site.PagesURL(in.Repository)
	}
	if in.SiteURL == "" {
		in.SiteURL = site.PublicSiteURL()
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

// pageStyle is what differs between reports/README.md and the public README.
type pageStyle struct {
	// reportPrefix is prepended to links to the other reports ("" inside
	// reports/, "reports/" from the repository root).
	reportPrefix string
	// public adds the site link and the status block read from index.json.
	public bool
}

// Render builds reports/README.md.
func Render(in Input) string {
	return render(in, pageStyle{})
}

func render(in Input, style pageStyle) string {
	in = in.normalized()
	sections := Sections(in)
	s := in.Quality
	o := s.Outputs
	var b strings.Builder
	w := func(format string, args ...any) { b.WriteString(fmt.Sprintf(format, args...)) }

	w("<div dir=\"rtl\">\n\n")
	if style.public {
		w("# 🚀 کانفیگ‌های رایگان و تست‌شده‌ی V2Ray\n\n")
		w("🌐 **سایت (ساده‌ترین راه، با دکمه‌ی کپی و کد QR):** %s\n\n", in.SiteURL)
	} else {
		w("# 🚀 همه‌ی لینک‌های اشتراک\n\n")
	}
	w("**آخرین به‌روزرسانی:** %s\n\n", updatedLine(in.GeneratedAt))
	w("این صفحه هر بار که ربات اجرا می‌شود (هر ۸ ساعت) از نو ساخته می‌شود و **فقط فایل‌هایی را نشان می‌دهد که در همین اجرا واقعاً ساخته شده‌اند**. یکی از لینک‌ها را کپی کنید و در برنامه‌تان (v2rayNG، Hiddify، NekoBox، Streisand، v2rayN، Clash یا sing-box) به‌عنوان «اشتراک / Subscription» اضافه کنید.\n\n")
	w("هر لینک سه نشانی دارد: **raw** (گیت‌هاب)، **jsDelivr** (اگر گیت‌هاب باز نشد) و **Pages** (صفحه‌ی [GitHub Pages](%s)).\n\n", in.PagesURL)

	if len(sections) == 0 {
		w("> ⏳ هنوز هیچ فایل خروجی‌ای ساخته نشده است. بعد از اولین اجرای موفق ورک‌فلو «Collect» لینک‌ها این‌جا ظاهر می‌شوند.\n\n")
	} else {
		first := sections[0].Links[0]
		w("**پیشنهاد اول:** «%s» (%s کانفیگ)\n\n```\n%s\n```\n\n", first.Title, count(first.Count), first.Raw)
	}

	if style.public {
		writeIndexStatus(&b, in.Root)
	}
	if s.Engine != "" {
		w("| 📊 وضعیت این اجرا | تعداد |\n|---|---:|\n")
		w("| کانفیگ‌های سالم (تست واقعی) | %s |\n", count(o.Working))
		w("| آی‌پی خانگی تمیز (residential) | %s |\n", count(o.Residential))
		w("| مناسب هوش مصنوعی (ai_ok) | %s |\n", count(o.AIOK))
		w("| سخت‌گیرانه 💎 (strict) | %s |\n", count(o.Strict))
		w("| کشورها | %s |\n", count(len(o.WorkingByCountry)))
		w("| تست‌شده در این اجرا | %s |\n", count(s.Tests.Tested))
		w("| موتور تست | `%s` |\n\n", engineName(s.Engine))
	}

	if len(sections) > 0 {
		w("**فهرست:** ")
		parts := make([]string, 0, len(sections))
		for _, section := range sections {
			parts = append(parts, fmt.Sprintf("[%s %s](#%s)", Emoji(section.Icon), section.Title, anchor(section)))
		}
		w("%s\n\n", strings.Join(parts, " · "))
	}

	for _, section := range sections {
		w("<a id=\"%s\"></a>\n\n## %s %s\n\n", anchor(section), Emoji(section.Icon), section.Title)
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
	writeSourceHealth(&b, in, style.reportPrefix)

	w("## ❓ راهنمای سریع\n\n")
	w("1. لینک را کپی کنید.\n")
	w("2. **v2rayNG:** منوی ☰ ← «گروه اشتراک» ← ➕ ← لینک را بچسبانید ← ذخیره ← «به‌روزرسانی اشتراک».\n")
	w("3. **Hiddify / NekoBox / Streisand / v2rayN:** دکمه‌ی ➕ ← «افزودن از کلیپ‌بورد».\n")
	w("4. **Clash / sing-box:** لینک `best.yaml` یا `best.json` را به‌عنوان پروفایل (نه اشتراک v2ray) اضافه کنید.\n")
	w("5. اگر `raw.githubusercontent.com` باز نشد، لینک **jsDelivr** یا **Pages** را امتحان کنید.\n\n")
	w("> ⚠️ همه‌ی تست‌ها روی سرورهای گیت‌هاب **خارج از ایران** انجام می‌شود؛ نتیجه داخل ایران (به‌خاطر فیلترینگ) ممکن است فرق کند. همه‌ی کانفیگ‌ها از منابع عمومی جمع‌آوری شده‌اند.\n\n")
	w("</div>\n\n---\n\n")

	w("## English (short)\n\n")
	w("Updated `%s UTC`; refreshed every 8 hours. Every link below points to a file written by this run. Copy one into v2rayNG / Hiddify / NekoBox / Clash / sing-box as a subscription.\n\n", in.GeneratedAt.UTC().Format("2006-01-02 15:04"))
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
	if style.public {
		w("Website: %s\n\n", in.SiteURL)
	}
	w("Tests run from GitHub Actions servers outside Iran; results inside Iran may differ. Public sources only.\n")
	if style.public {
		writeRussian(&b, in, sections)
	}
	return b.String()
}

// RenderPublic builds README.md of the public configs repository: the full
// Persian page with every existing subscription file, then the short English
// and Russian sections. Report links point into reports/.
func RenderPublic(in Input) string {
	return render(in, pageStyle{reportPrefix: "reports/", public: true})
}

// WritePublic renders the public README to path.
func WritePublic(path string, in Input) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return writeIfChanged(path, []byte(RenderPublic(in)))
}

// writeIndexStatus adds the run summary from output/index.json (the public
// README is built after the run, without the in-memory quality summary).
func writeIndexStatus(b *strings.Builder, root string) {
	content, err := os.ReadFile(filepath.Join(root, "output", "index.json"))
	if err != nil {
		return
	}
	var index struct {
		Working    int            `json:"working_configs"`
		Countries  int            `json:"countries"`
		ByProtocol map[string]int `json:"working_by_protocol"`
	}
	if json.Unmarshal(content, &index) != nil || index.Working == 0 {
		return
	}
	fmt.Fprintf(b, "| 📊 وضعیت آخرین اجرا | تعداد |\n|---|---:|\n")
	fmt.Fprintf(b, "| کانفیگ‌های سالم (تست واقعی) | %s |\n", count(index.Working))
	if index.Countries > 0 {
		fmt.Fprintf(b, "| کشورها | %s |\n", count(index.Countries))
	}
	protocols := make([]string, 0, len(index.ByProtocol))
	for name := range index.ByProtocol {
		protocols = append(protocols, name)
	}
	sort.Strings(protocols)
	for _, name := range protocols {
		fmt.Fprintf(b, "| پروتکل `%s` | %s |\n", name, count(index.ByProtocol[name]))
	}
	b.WriteString("\n")
}

// writeRussian adds the short Russian section with the main subscriptions.
func writeRussian(b *strings.Builder, in Input, sections []site.Section) {
	b.WriteString("\n## Русский (кратко)\n\n")
	fmt.Fprintf(b, "Бесплатные проверенные конфигурации V2Ray, обновляются каждые 6 часов. Обновлено: `%s UTC`. Сайт: %s\n\n", in.GeneratedAt.UTC().Format("2006-01-02 15:04"), in.SiteURL)
	names := map[string]string{
		"output/best/light_base64.txt":    "лёгкий пакет",
		"output/best/best_50_base64.txt":  "лучшие 50",
		"output/best/best_200_base64.txt": "лучшие 200",
		"output/best/fast_base64.txt":     "быстрые",
		"output/best/iran_base64.txt":     "для Ирана (оценка)",
		"output/working/all_base64.txt":   "все рабочие",
	}
	order := []string{"output/best/light_base64.txt", "output/best/best_50_base64.txt", "output/best/best_200_base64.txt", "output/best/fast_base64.txt", "output/best/iran_base64.txt", "output/working/all_base64.txt"}
	links := map[string]site.Link{}
	for _, section := range sections {
		for _, l := range section.Links {
			links[l.Path] = l
		}
	}
	listed := false
	for _, path := range order {
		l, ok := links[path]
		if !ok {
			continue
		}
		if !listed {
			b.WriteString("| Подписка | Конфигов | Ссылки |\n|---|---:|---|\n")
			listed = true
		}
		fmt.Fprintf(b, "| %s | %s | [raw](%s) · [jsDelivr](%s) · [Pages](%s) |\n", names[path], plainCount(l.Count), l.Raw, l.JSDelivr, l.Pages)
	}
	if listed {
		b.WriteString("\n")
	}
	b.WriteString("Тесты выполняются на серверах вне Ирана; доступность в Иране может отличаться. Только публичные источники.\n")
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

// sectionEmoji maps the site's icon ids (SVG symbols on the site, which
// Markdown cannot show) to emoji for the README headings and index.
var sectionEmoji = map[string]string{
	"star": "⭐", "shield": "🛡️", "gauge": "⚡", "lock": "🔒", "package": "📦",
	"send": "✈️", "home": "🏠", "cpu": "🤖", "cloud": "☁️", "phone": "📱",
	"globe": "🌍", "layers": "🧩", "split": "✂️",
}

// Emoji is the README glyph of a site icon id; unknown ids get a neutral
// bullet instead of leaking the id itself into the page.
func Emoji(icon string) string {
	if e, ok := sectionEmoji[icon]; ok {
		return e
	}
	return "🔹"
}

// failureLabel names a failed source in the public report without its URL:
// a Telegram channel by its public name, every other source by its short
// source ID (subscription URLs often carry a personal token).
func failureLabel(result domain.ProviderResult) string {
	if result.SourceKind == domain.SourceTelegram {
		if name := domain.NormalizeChannelName(result.SourceURL); name != "" {
			return name
		}
	}
	return domain.SourceID(result.SourceURL)
}

func writeSourceHealth(b *strings.Builder, in Input, reportPrefix string) {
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
				failures = append(failures, failureLabel(result))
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
			w(" (جست‌وجوی کد گیت‌هاب: %s)", domain.RedactSubscriptionTokens(d.CodeSearchNote))
		}
		w("\n\n")
	}
	var reports []string
	for _, r := range [][2]string{{"quality.md", "گزارش فنی کامل"}, {"collector_stats.md", "آمار اجرا"}, {"channels-health.md", "سلامت کانال‌ها"}, {"sources-health.md", "سلامت اشتراک‌ها"}} {
		if _, err := os.Stat(filepath.Join(in.Root, "reports", r[0])); err == nil {
			reports = append(reports, fmt.Sprintf("%s: [%s](%s%s)", r[1], r[0], reportPrefix, r[0]))
		}
	}
	if len(reports) > 0 {
		w("%s\n\n", strings.Join(reports, " · "))
	}
}
