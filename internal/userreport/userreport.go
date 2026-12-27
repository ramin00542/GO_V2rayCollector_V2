// Package userreport writes reports/README.md: a simple, need-oriented page
// (Persian first, short English part) that tells a non-technical user which
// subscription link to copy.
package userreport

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
)

// DefaultRepository is used when GITHUB_REPOSITORY is not set.
const DefaultRepository = "ramin00542/GO_V2rayCollector_V2"

// Discovery is the discovery part of the run, already summarized.
type Discovery struct {
	NewCandidates    int
	ChannelsChecked  int
	SourcesChecked   int
	ChannelsPromoted []string
	SourcesPromoted  []string
	CodeSearchNote   string
}

// Input is everything the page shows.
type Input struct {
	GeneratedAt time.Time
	Repository  string // owner/name
	Branch      string
	Quality     quality.Summary
	Providers   []domain.ProviderResult // nil when collection did not run
	Discovery   *Discovery
}

// Links builds raw and jsDelivr URLs for a repository path.
type Links struct{ Repository, Branch string }

// Raw returns the raw.githubusercontent.com URL.
func (l Links) Raw(path string) string {
	return "https://raw.githubusercontent.com/" + l.Repository + "/" + l.Branch + "/" + path
}

// JSDelivr returns the jsDelivr CDN mirror (useful where GitHub raw is slow
// or filtered).
func (l Links) JSDelivr(path string) string {
	return "https://cdn.jsdelivr.net/gh/" + l.Repository + "@" + l.Branch + "/" + path
}

func (l Links) pair(path string) string {
	return fmt.Sprintf("[raw](%s) · [jsDelivr](%s)", l.Raw(path), l.JSDelivr(path))
}

// TehranTime formats t in Asia/Tehran, falling back to the fixed +03:30
// offset when the zone database is missing.
func TehranTime(t time.Time) string {
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		location = time.FixedZone("IRST", 3*3600+1800)
	}
	return t.In(location).Format("2006-01-02 15:04")
}

// Write renders the page to path.
func Write(path string, in Input) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(Render(in)), 0644)
}

// Render builds the markdown.
func Render(in Input) string {
	if in.Repository == "" {
		in.Repository = DefaultRepository
	}
	if in.Branch == "" {
		in.Branch = "main"
	}
	l := Links{Repository: in.Repository, Branch: in.Branch}
	s := in.Quality
	o := s.Outputs
	var b strings.Builder
	w := func(format string, args ...any) { b.WriteString(fmt.Sprintf(format, args...)) }

	w("<div dir=\"rtl\">\n\n")
	w("# 🚀 لینک‌های اشتراک امروز\n\n")
	w("**آخرین به‌روزرسانی:** `%s` به وقت تهران — `%s UTC`\n\n", TehranTime(in.GeneratedAt), in.GeneratedAt.UTC().Format("2006-01-02 15:04"))
	w("این صفحه هر بار که ربات اجرا می‌شود (هر ۲۰ دقیقه) از نو ساخته می‌شود. فقط کافی است **یکی از لینک‌ها را کپی کنید** و در برنامه‌تان (v2rayNG، Hiddify، NekoBox، Streisand، Clash یا sing-box) به‌عنوان «اشتراک / Subscription» اضافه کنید.\n\n")
	w("| 📊 وضعیت | تعداد |\n|---|---:|\n")
	w("| کانفیگ‌های سالم (تست واقعی) | %d |\n", o.Working)
	w("| آی‌پی خانگی تمیز (residential) | %d |\n", o.Residential)
	w("| مناسب هوش مصنوعی (ai_ok) | %d |\n", o.AIOK)
	w("| کشورها | %d |\n", len(o.WorkingByCountry))
	w("| تست‌شده در این اجرا | %d |\n\n", s.Tests.Tested)

	w("## ⭐ بهترین کانفیگ‌ها (پیشنهاد اول)\n\n")
	w("اگر نمی‌دانید کدام را انتخاب کنید، همین لینک را بردارید (۵۰ کانفیگ برتر بر اساس پایداری، سرعت و تازگی):\n\n")
	if len(o.Best) > 0 {
		sizes := make([]int, 0, len(o.Best))
		for size := range o.Best {
			sizes = append(sizes, size)
		}
		sort.Ints(sizes)
		w("```\n%s\n```\n\n", l.Raw(fmt.Sprintf("output/best/best_%d_base64.txt", sizes[0])))
		w("| لیست | تعداد | لینک |\n|---|---:|---|\n")
		for _, size := range sizes {
			w("| %d تای برتر | %d | %s |\n", size, o.Best[size], l.pair(fmt.Sprintf("output/best/best_%d_base64.txt", size)))
		}
		w("| همه‌ی کانفیگ‌های سالم | %d | %s |\n\n", o.Working, l.pair("output/working/all_base64.txt"))
	}

	w("## ⚡ کم‌ترین پینگ\n\n")
	w("مرتب‌شده بر اساس تأخیر (پینگ) از سرورهای گیت‌هاب: %d کانفیگ — %s\n\n", o.LowPing, l.pair("output/best/low_ping_base64.txt"))

	w("## 🤖 مناسب هوش مصنوعی (ChatGPT / Gemini / Claude)\n\n")
	w("کانفیگ‌هایی که از داخل همان تونل، سرویس‌های هوش مصنوعی آن‌ها را «منطقه‌ی مسدود» تشخیص ندادند (فقط درخواست ناشناس، بدون ورود به حساب): **%d کانفیگ** — %s\n\n", o.AIOK, l.pair("output/ai/configs_base64.txt"))
	w("> تضمینی نیست که هر سرویس آن آی‌پی را بپذیرد؛ اگر یکی کار نکرد، بعدی را امتحان کنید.\n\n")

	w("## 🏠 آی‌پی تمیز و خانگی (Residential)\n\n")
	w("آی‌پی خروجی واقعی هر کانفیگ از داخل تونل خوانده می‌شود (نه آی‌پی سرور یا CDN). «خانگی» یعنی اینترنت خانگی یا موبایل، نه دیتاسنتر، و در هیچ لیست سیاهی نیست.\n\n")
	w("| لیست | تعداد | لینک |\n|---|---:|---|\n")
	w("| خانگی + تمیز | %d | %s |\n", o.Residential, l.pair("output/residential/configs_base64.txt"))
	w("| آی‌پی تمیز (شامل دیتاسنتر) | %d | %s |\n", o.Clean, l.pair("output/clean_ip/clean_configs_base64.txt"))
	w("| جزئیات آی‌پی‌های خانگی (JSON) | %d IP | [raw](%s) |\n\n", o.ResidentialIPs, l.Raw("output/residential/ips.json"))

	if cdn := s.CDN; cdn.Ran {
		w("## ☁️ آی‌پی تمیز Cloudflare\n\n")
		w("آی‌پی‌های سریع Cloudflare و نسخه‌هایی از کانفیگ‌های پشت CDN که روی همین آی‌پی‌ها تست شده‌اند.\n\n")
		w("| لیست | تعداد | لینک |\n|---|---:|---|\n")
		w("| کانفیگ‌های CDN با آی‌پی تمیز | %d | %s |\n", cdn.Working, l.pair("output/cdn_clean/configs_base64.txt"))
		w("| لیست آی‌پی‌ها | %d | [raw](%s) · [jsDelivr](%s) |\n\n", cdn.Clean, l.Raw("output/cdn_clean/ips.txt"), l.JSDelivr("output/cdn_clean/ips.txt"))
		w("> بهترین آی‌پی تمیز به اپراتور اینترنت شما در ایران بستگی دارد و این اسکن از سرورهای خارج از ایران انجام شده؛ چند آی‌پی را روی اینترنت خودتان امتحان کنید.\n\n")
	}

	w("## 🌍 بر اساس کشور\n\n")
	countries := sortedKeys(o.WorkingByCountry)
	if len(countries) == 0 {
		w("هنوز داده‌ای نیست.\n\n")
	} else {
		w("| کشور | سالم | خانگی | لینک همه | لینک خانگی |\n|---|---:|---:|---|---|\n")
		for _, country := range countries {
			residential := "—"
			if o.ResidentialByCountry[country] > 0 {
				residential = l.pair("output/residential/countries/" + country + "_base64.txt")
			}
			w("| %s %s | %d | %d | %s | %s |\n", linkinfo.Flag(country), country, o.WorkingByCountry[country], o.ResidentialByCountry[country], l.pair("output/working/countries/"+country+"_base64.txt"), residential)
		}
		w("\n")
	}

	w("## 🧩 بر اساس پروتکل\n\n")
	protocols := sortedKeys(o.WorkingByProtocol)
	if len(protocols) > 0 {
		w("| پروتکل | سالم | لینک |\n|---|---:|---|\n")
		for _, protocol := range protocols {
			w("| `%s` | %d | %s |\n", protocol, o.WorkingByProtocol[protocol], l.pair("output/working/protocols/"+protocol+"_base64.txt"))
		}
		w("\n")
	}

	w("## 📱 برای Clash و sing-box\n\n")
	w("| برنامه | تعداد | لینک |\n|---|---:|---|\n")
	w("| Clash Meta / Mihomo / Clash Verge | %d | %s |\n", o.ClashCount, l.pair("output/clash/best.yaml"))
	w("| sing-box / Hiddify / NekoBox | %d | %s |\n\n", o.SingBoxSize, l.pair("output/singbox/best.json"))

	w("## 🩺 سلامت منابع\n\n")
	writeSourceHealth(&b, in)

	w("## ❓ راهنمای سریع\n\n")
	w("1. لینک را کپی کنید (روی دکمه‌ی کپی کنار کادر بزنید).\n")
	w("2. **v2rayNG:** منوی ☰ ← «گروه اشتراک» ← ➕ ← لینک را بچسبانید ← ذخیره ← «به‌روزرسانی اشتراک».\n")
	w("3. **Hiddify / NekoBox / Streisand:** دکمه‌ی ➕ ← «افزودن از کلیپ‌بورد».\n")
	w("4. **Clash / sing-box:** لینک فایل `best.yaml` یا `best.json` را به‌عنوان پروفایل اضافه کنید.\n")
	w("5. اگر `raw.githubusercontent.com` باز نشد، لینک **jsDelivr** را امتحان کنید.\n\n")
	w("> ⚠️ همه‌ی تست‌ها روی سرورهای گیت‌هاب **خارج از ایران** انجام می‌شود؛ نتیجه داخل ایران (به‌خاطر فیلترینگ) ممکن است فرق کند. همه‌ی کانفیگ‌ها از منابع عمومی جمع‌آوری شده‌اند.\n\n")
	w("</div>\n\n---\n\n")

	w("## English (short)\n\n")
	w("Updated `%s UTC`. Copy one link into v2rayNG / Hiddify / NekoBox / Clash / sing-box as a subscription.\n\n", in.GeneratedAt.UTC().Format("2006-01-02 15:04"))
	w("| Need | Configs | Link |\n|---|---:|---|\n")
	if len(o.Best) > 0 {
		sizes := sortedInts(o.Best)
		w("| Best overall (top %d) | %d | %s |\n", sizes[0], o.Best[sizes[0]], l.pair(fmt.Sprintf("output/best/best_%d_base64.txt", sizes[0])))
	}
	w("| Lowest ping | %d | %s |\n", o.LowPing, l.pair("output/best/low_ping_base64.txt"))
	w("| AI services (ai_ok) | %d | %s |\n", o.AIOK, l.pair("output/ai/configs_base64.txt"))
	w("| Clean residential exit IP | %d | %s |\n", o.Residential, l.pair("output/residential/configs_base64.txt"))
	if s.CDN.Ran {
		w("| Cloudflare clean-IP variants | %d | %s |\n", s.CDN.Working, l.pair("output/cdn_clean/configs_base64.txt"))
	}
	w("| All working | %d | %s |\n", o.Working, l.pair("output/working/all_base64.txt"))
	w("| Clash Meta | %d | %s |\n", o.ClashCount, l.pair("output/clash/best.yaml"))
	w("| sing-box | %d | %s |\n\n", o.SingBoxSize, l.pair("output/singbox/best.json"))
	w("Per-country and per-protocol links are in the Persian tables above. Tests run from GitHub Actions servers outside Iran; results inside Iran may differ. Public sources only.\n")
	return b.String()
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
				w("| %s | %d | %d | %d |\n", label, t.ok, t.failed, t.configs)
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
	w("گزارش فنی کامل: [quality.md](quality.md)\n\n")
}

func sortedKeys(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for key, count := range counts {
		if count > 0 {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	return keys
}

func sortedInts(counts map[int]int) []int {
	keys := make([]int, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Ints(keys)
	return keys
}
