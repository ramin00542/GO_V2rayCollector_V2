// Package site builds the static GitHub Pages site: one Persian (RTL) page
// that lists the subscription links by need, with raw / jsDelivr / Pages
// mirrors, copy buttons, QR codes drawn at build time and a client-side
// filter. It reads only the committed output/ files and never touches the
// network, so it runs the same in CI, in the publish step and locally.
package site

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/qr"
)

// DefaultRepository is the public, configs-only repository that serves every
// generated link (raw, jsDelivr, GitHub Pages). The source repository is
// private, so a link into it is a 404 for users: never default to it, and
// never derive the link repository from GITHUB_REPOSITORY (in Actions that
// names the private source repository).
const DefaultRepository = "ramin00542/v2ray-configs"

// DefaultSiteURL is the always-fresh site (Cloudflare), redeployed by every
// Collect run.
const DefaultSiteURL = "https://v2collector.ramin0057.workers.dev/"

// PublicRepository is the owner/name used in generated links: PUBLIC_REPO
// when set, otherwise DefaultRepository.
func PublicRepository() string {
	if repo := strings.TrimSpace(os.Getenv("PUBLIC_REPO")); repo != "" {
		return repo
	}
	return DefaultRepository
}

// PublicBranch is the branch of the public repository: PUBLIC_BRANCH when
// set, otherwise main. The source branch (GITHUB_REF_NAME) is never used.
func PublicBranch() string {
	if branch := strings.TrimSpace(os.Getenv("PUBLIC_BRANCH")); branch != "" {
		return branch
	}
	return "main"
}

// PublicPagesURL is the GitHub Pages base of the public repository:
// PUBLIC_PAGES_URL when set, otherwise derived from PublicRepository.
func PublicPagesURL() string {
	if url := strings.TrimSpace(os.Getenv("PUBLIC_PAGES_URL")); url != "" {
		if !strings.HasSuffix(url, "/") {
			url += "/"
		}
		return url
	}
	return PagesURL(PublicRepository())
}

// PublicSiteURL is the site linked from the generated pages: PUBLIC_SITE_URL
// when set, otherwise DefaultSiteURL.
func PublicSiteURL() string {
	if url := strings.TrimSpace(os.Getenv("PUBLIC_SITE_URL")); url != "" {
		return url
	}
	return DefaultSiteURL
}

// Options configure a build.
type Options struct {
	Root       string // project root (contains output/)
	OutDir     string // where the site is written; replaced on every build
	Repository string // owner/name
	Branch     string
	PagesURL   string // with a trailing slash; derived from Repository when empty
	Now        time.Time
}

// Link is one subscription file on the page.
type Link struct {
	ID       string
	Title    string
	Note     string
	Path     string // repository path, e.g. output/best/best_50_base64.txt
	Count    int    // configs (or IPs); -1 when unknown
	Unit     string // what Count counts: کانفیگ, آی‌پی or پروکسی
	Raw      string
	JSDelivr string
	Pages    string
	QR       []QRImage
	Search   string
	// Apps are one-tap import links (deep links) for client apps that
	// can read this file, built from the Pages mirror.
	Apps []AppLink
}

// AppLink is a deep link that opens a client app and asks it to add the
// subscription. The schemes are the apps' own documented URL schemes.
type AppLink struct {
	Label string
	URL   template.URL // custom scheme; html/template would blank a string
}

// QRImage is one pre-rendered QR code.
type QRImage struct {
	Label string
	File  string // relative to the site root
}

// Section groups links for one need.
type Section struct {
	ID    string
	Icon  string
	Title string
	Intro string
	Links []Link
}

// MTProxyRow is one live-tested Telegram proxy on the page.
type MTProxyRow struct {
	Server  string `json:"server"`
	Port    int    `json:"port"`
	Link    string `json:"link"`
	Latency int    `json:"latency_ms"`
}

// TopConfig is one row of the top-configs table (output/best/top.json):
// a highest-scored working config with its measured latency. Speed is
// not measured anywhere in the pipeline, so none is shown.
type TopConfig struct {
	Link      string  `json:"link"`
	Country   string  `json:"country"`
	Protocol  string  `json:"protocol"`
	LatencyMs int     `json:"latency_ms"`
	Score     float64 `json:"score"`
	Name      string  `json:"-"`
	// Endpoint distinguishes rows that share country, protocol and
	// ping: masked host, port and transport/security, e.g.
	// "173.232.•.•:19999 · tcp". The full host stays in the copy link.
	Endpoint string `json:"-"`
}

// CleanIP is one row of the Cloudflare clean-IP table.
type CleanIP struct {
	IP      string `json:"ip"`
	Latency int    `json:"latency_ms"`
}

// Page is the template's data.
type Page struct {
	UpdatedFa    string
	UpdatedISO   string
	Repository   string
	RepoURL      string
	PagesURL     string
	Sections     []Section
	Map          []MapCountry
	MapList      []MapCountry
	MTProxies    []MTProxyRow
	MTProxyTotal int // all live proxies, for the "top 30 of N" label
	TopConfigs   []TopConfig
	CleanIPs     []CleanIP
	CleanIPTotal int
	CleanIPsText string
	Empty        bool
}

// Result summarizes a build.
type Result struct {
	Links   int
	Files   int // subscription files mirrored into the site
	Updated time.Time
}

// normalize fills the defaults of opts.
func normalize(opts Options) Options {
	if opts.Root == "" {
		opts.Root = "."
	}
	if opts.OutDir == "" {
		opts.OutDir = filepath.Join(opts.Root, "site")
	}
	if opts.Repository == "" {
		opts.Repository = PublicRepository()
		if opts.PagesURL == "" {
			opts.PagesURL = PublicPagesURL()
		}
	}
	if opts.Branch == "" {
		opts.Branch = PublicBranch()
	}
	if opts.PagesURL == "" {
		opts.PagesURL = PagesURL(opts.Repository)
	}
	if !strings.HasSuffix(opts.PagesURL, "/") {
		opts.PagesURL += "/"
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}
	return opts
}

// Catalog lists the published subscription files by need, exactly as the
// Pages site does, without writing anything. Only files that exist and are
// not empty are listed, so every link it returns points to a real file.
func Catalog(opts Options) []Section {
	opts = normalize(opts)
	b := &builder{opts: opts, output: filepath.Join(opts.Root, "output"), catalog: true}
	return b.sections()
}

// LatestGeneratedAt is the newest generated_at among the quality outputs
// under root/output, or zero.
func LatestGeneratedAt(root string) time.Time {
	return latestGeneratedAt(filepath.Join(root, "output"))
}

// Build writes the site into opts.OutDir.
func Build(opts Options) (Result, error) {
	opts = normalize(opts)
	output := filepath.Join(opts.Root, "output")
	b := &builder{opts: opts, output: output, files: map[string][]byte{}}
	sections := b.sections()

	updated := latestGeneratedAt(output)
	if updated.IsZero() {
		updated = opts.Now
	}
	page := Page{
		UpdatedFa:  FormatTehran(updated),
		UpdatedISO: updated.UTC().Format(time.RFC3339),
		Repository: opts.Repository,
		RepoURL:    "https://github.com/" + opts.Repository,
		PagesURL:   opts.PagesURL,
		Sections:   sections,
		TopConfigs: readTopConfigs(filepath.Join(output, "best", "top.json"), 20),
	}
	page.MTProxies, page.MTProxyTotal = readMTProxies(filepath.Join(output, "mtproto", "proxies.json"), 30)
	page.CleanIPs, page.CleanIPTotal = readCleanIPs(filepath.Join(output, "cdn_clean", "ips.json"), 10)
	if raw, err := os.ReadFile(filepath.Join(output, "cdn_clean", "ips.txt")); err == nil {
		page.CleanIPsText = strings.TrimSpace(string(raw))
	}
	links := 0
	for _, section := range sections {
		links += len(section.Links)
	}
	page.Empty = links == 0
	page.Map, page.MapList = mapCountries(sections)

	var html bytes.Buffer
	if err := pageTemplate.Execute(&html, page); err != nil {
		return Result{}, fmt.Errorf("render: %w", err)
	}
	b.files["index.html"] = html.Bytes()
	b.files[".nojekyll"] = nil
	b.files["_headers"] = []byte(HeadersFile(PublicSiteURL()))
	// The run summary is served next to the subscriptions, so the
	// Cloudflare site (which serves only the built site) has it too.
	if content, err := os.ReadFile(filepath.Join(output, "index.json")); err == nil && !b.catalog {
		b.files["sub/index.json"] = content
	}
	if err := b.commit(); err != nil {
		return Result{}, err
	}
	return Result{Links: links, Files: b.mirrored, Updated: updated}, nil
}

// HeadersFile is the site's _headers file. Cloudflare Workers static assets
// (the always-fresh site) apply it; GitHub Pages ignores it and serves it
// as a plain file. Subscription clients (Hiddify, v2rayNG, Streisand,
// Clash Meta) read profile-update-interval (hours) and profile-title
// ("base64:" + UTF-8 title) from the response, so an imported link shows
// a readable name and refreshes hourly. No subscription-userinfo header is
// sent: these are free configs without a traffic quota or expiry, and a
// made-up quota would mislead. Cloudflare allows 100 rules; one wildcard
// rule per header set keeps the file far below that and avoids two rules
// matching one path (their values would be joined).
func HeadersFile(siteURL string) string {
	var b strings.Builder
	b.WriteString("/sub/*\n")
	b.WriteString("  Access-Control-Allow-Origin: *\n")
	b.WriteString("  Cache-Control: public, max-age=300\n")
	b.WriteString("  X-Content-Type-Options: nosniff\n")
	b.WriteString("  profile-update-interval: 1\n")
	b.WriteString("  profile-title: base64:" + base64.StdEncoding.EncodeToString([]byte("V2Collector")) + "\n")
	if strings.HasPrefix(siteURL, "https://") && !strings.ContainsAny(siteURL, " \r\n") {
		b.WriteString("  profile-web-page-url: " + siteURL + "\n")
	}
	return b.String()
}

// PagesURL is the project site URL for owner/name.
func PagesURL(repository string) string {
	owner, name, _ := strings.Cut(repository, "/")
	return "https://" + strings.ToLower(owner) + ".github.io/" + name + "/"
}

type builder struct {
	opts     Options
	output   string
	files    map[string][]byte // site-relative path -> content
	mirrored int
	ids      map[string]int
	catalog  bool // list only: no mirrored files, no QR codes
}

// link adds the output file rel (relative to output/) if it exists.
func (b *builder) link(rel, title, note string) (Link, bool) {
	full := filepath.Join(b.output, filepath.FromSlash(rel))
	content, err := os.ReadFile(full)
	if err != nil || len(bytes.TrimSpace(content)) == 0 {
		return Link{}, false
	}
	repoPath := "output/" + rel
	// note is "display text|search tokens"; either side may be empty.
	displayNote, searchTokens, _ := strings.Cut(note, "|")
	id := b.uniqueID(strings.TrimSuffix(strings.NewReplacer("/", "-", "_", "-", ".", "-").Replace(rel), "-txt"))
	l := Link{
		ID:       id,
		Title:    title,
		Note:     displayNote,
		Path:     repoPath,
		Count:    countConfigs(full, content),
		Raw:      "https://raw.githubusercontent.com/" + b.opts.Repository + "/" + b.opts.Branch + "/" + repoPath,
		JSDelivr: "https://cdn.jsdelivr.net/gh/" + b.opts.Repository + "@" + b.opts.Branch + "/" + repoPath,
		Pages:    b.opts.PagesURL + "sub/" + rel,
		Unit:     "کانفیگ",
	}
	switch {
	case strings.HasPrefix(rel, "cdn_clean/ips"):
		l.Unit = "آی‌پی"
	case strings.HasPrefix(rel, "mtproto/"):
		l.Unit = "پروکسی"
	}
	l.Search = strings.ToLower(strings.Join([]string{title, displayNote, searchTokens, rel}, " "))
	if b.catalog {
		return l, true
	}
	b.files["sub/"+rel] = content
	b.mirrored++
	// One-tap buttons on every card that a client can import, country
	// and protocol cards included: a button that appears on one card
	// and not its neighbour reads as a bug.
	l.Apps = ImportLinks(rel, l.Pages, title)
	for _, mirror := range []struct{ label, kind, url string }{{"GitHub Pages", "pages", l.Pages}, {"raw", "raw", l.Raw}, {"jsDelivr", "jsdelivr", l.JSDelivr}} {
		code, err := qr.Encode([]byte(mirror.url))
		if err != nil {
			continue
		}
		file := "qr/" + id + "-" + mirror.kind + ".svg"
		b.files[file] = []byte(code.SVG(176))
		l.QR = append(l.QR, QRImage{Label: mirror.label, File: file})
	}
	return l, true
}

func (b *builder) uniqueID(id string) string {
	if b.ids == nil {
		b.ids = map[string]int{}
	}
	b.ids[id]++
	if n := b.ids[id]; n > 1 {
		return id + "-" + strconv.Itoa(n)
	}
	return id
}

func (b *builder) add(section *Section, rel, title, note string) {
	if l, ok := b.link(rel, title, note); ok {
		section.Links = append(section.Links, l)
	}
}

var bestFile = regexp.MustCompile(`^best_(\d+)_base64\.txt$`)

// ChunkSize is the number of configs per file of output/working/chunks
// (sub1, sub2, ...). Some clients refuse or choke on one large
// subscription; 500 is what the large public collectors use.
const ChunkSize = 500

var chunkFile = regexp.MustCompile(`^sub(\d+)_base64\.txt$`)

// chunkNumbers lists the chunk numbers present in dir, ascending.
func chunkNumbers(dir string) []int {
	var numbers []int
	for _, name := range listDir(dir) {
		if m := chunkFile.FindStringSubmatch(name); m != nil {
			n, _ := strconv.Atoi(m[1])
			numbers = append(numbers, n)
		}
	}
	sort.Ints(numbers)
	return numbers
}

// ImportLinks returns the one-tap import links for the file rel (relative
// to output/) served at subURL, or nil when no client imports it:
//
//   - base64 v2ray subscriptions: Hiddify (hiddify://import/<url>#name),
//     v2rayNG (v2rayng://install-sub?url=...&name=...) and Streisand
//     (streisand://import/<url>#name);
//   - Clash/mihomo YAML: clash://install-config?url=...&name=... (Clash
//     Verge, Clash Meta for Android, FlClash) and Hiddify;
//   - sing-box JSON: sing-box://import-remote-profile?url=...#name (the
//     official apps) and Hiddify.
//
// Schemes as documented by hiddify.com/app/URL-Scheme,
// clashvergerev.com/en/guide/url_schemes and sing-box.sagernet.org.
func ImportLinks(rel, subURL, name string) []AppLink {
	if subURL == "" {
		return nil
	}
	enc := url.QueryEscape(subURL)
	// %20 rather than "+" for spaces: not every app decodes "+" in a query.
	encName := strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
	frag := (&url.URL{Fragment: name}).EscapedFragment()
	hiddify := AppLink{"Hiddify", template.URL("hiddify://import/" + subURL + "#" + frag)}
	switch {
	case strings.HasSuffix(rel, "_base64.txt") && !strings.HasPrefix(rel, "cdn_clean/ips") && !strings.HasPrefix(rel, "mtproto/"):
		return []AppLink{
			hiddify,
			{"v2rayNG", template.URL("v2rayng://install-sub?url=" + enc + "&name=" + encName)},
			{"Streisand", template.URL("streisand://import/" + subURL + "#" + frag)},
		}
	case strings.HasPrefix(rel, "clash/") && strings.HasSuffix(rel, ".yaml"):
		return []AppLink{
			{"Clash", template.URL("clash://install-config?url=" + enc + "&name=" + encName)},
			hiddify,
		}
	case strings.HasPrefix(rel, "singbox/") && strings.HasSuffix(rel, ".json"):
		return []AppLink{
			{"sing-box", template.URL("sing-box://import-remote-profile?url=" + enc + "#" + frag)},
			hiddify,
		}
	}
	return nil
}

func (b *builder) sections() []Section {
	var out []Section
	push := func(s Section) {
		if len(s.Links) > 0 {
			out = append(out, s)
		}
	}

	best := Section{ID: "best", Icon: "star", Title: "بهترین کانفیگ‌ها", Intro: "اگر نمی‌دانید کدام را بردارید، همین را بردارید: کانفیگ‌های برتر بر اساس پایداری، سرعت و تازگی، با سهم متعادل از هر پروتکل."}
	var sizes []int
	for _, name := range listDir(filepath.Join(b.output, "best")) {
		if m := bestFile.FindStringSubmatch(name); m != nil {
			n, _ := strconv.Atoi(m[1])
			sizes = append(sizes, n)
		}
	}
	sort.Ints(sizes)
	for _, n := range sizes {
		b.add(&best, fmt.Sprintf("best/best_%d_base64.txt", n), fmt.Sprintf("%s کانفیگ برتر", Digits(strconv.Itoa(n))), "معیار: امتیاز ترکیبی شکل کانفیگ (۵۵٪) و کیفیت اندازه‌گیری‌شده (۴۵٪)، با سهم متعادل پروتکل‌ها و سقف تنوع سرور و زیرشبکه.|best top")
	}
	b.add(&best, "working/all_base64.txt", "همه‌ی کانفیگ‌های سالم", "معیار: هر کانفیگی که در تست اخیر سالم بوده، به همان ترتیب امتیاز ترکیبی.|all working")
	push(best)

	chunks := Section{ID: "chunks", Icon: "split", Title: "اشتراک تکه‌تکه", Intro: fmt.Sprintf("همه‌ی کانفیگ‌های سالم در فایل‌های حداکثر %sتایی، به همان ترتیب امتیاز (تکه‌ی ۱ بهترین‌ها را دارد). برای برنامه‌هایی که اشتراک بزرگ را باز نمی‌کنند یا روی گوشی کند می‌شوند؛ یک یا چند تکه را جداگانه اضافه کنید.", Digits(strconv.Itoa(ChunkSize)))}
	for _, n := range chunkNumbers(filepath.Join(b.output, "working", "chunks")) {
		b.add(&chunks, fmt.Sprintf("working/chunks/sub%d_base64.txt", n), fmt.Sprintf("تکه‌ی %s", Digits(strconv.Itoa(n))), fmt.Sprintf("chunk split part sub%d", n))
	}
	push(chunks)

	iran := Section{ID: "iran", Icon: "shield", Title: "سطح ایران", Intro: "کانفیگ‌های سالمی که شکل ترافیکشان، مثل Reality با دامنه‌ی معتبر یا TLS پشت CDN روی پورت ۴۴۳، احتمال ماندن و دسترسی از داخل ایران را بیشتر می‌کند. این برآورد بر اساس ویژگی خود کانفیگ است؛ تست‌ها از سرورهای خارج از ایران انجام می‌شوند و اندازه‌گیری از داخل ایران نیست، پس اگر یکی کار نکرد بعدی را امتحان کنید."}
	b.add(&iran, "best/iran_base64.txt", "کانفیگ‌های سطح ایران", "معیار: امتیاز شکل کانفیگ دست‌کم ۶۰ از ۱۰۰ (Reality با SNI معتبر و TLS پشت CDN روی ۴۴۳ بالاترین امتیاز را می‌گیرند)؛ برآورد است، نه اندازه‌گیری داخل ایران.|iran tehran access reality cdn")
	b.add(&iran, "clash/iran.yaml", "سطح ایران برای Clash", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|iran clash mihomo yaml")
	b.add(&iran, "singbox/iran.json", "سطح ایران برای sing-box", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|iran sing-box singbox hiddify json")
	push(iran)

	fast := Section{ID: "fast", Icon: "gauge", Title: "سطح سریع", Intro: "کانفیگ‌های سالمی که کمترین تأخیر اندازه‌گیری‌شده و سابقه‌ی پایدار دارند. تأخیر از سرورهای گیت‌هاب خارج از ایران سنجیده شده، پس سرعت داخل ایران ممکن است فرق کند."}
	b.add(&fast, "best/fast_base64.txt", "کانفیگ‌های سطح سریع", "معیار: تأخیر اندازه‌گیری‌شده حداکثر ۲۵۰ میلی‌ثانیه و امتیاز پایداری دست‌کم ۰٫۵۵، مرتب‌شده با شکل کانفیگ و کیفیت.|fast low latency speed")
	b.add(&fast, "clash/fast.yaml", "سطح سریع برای Clash", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|fast clash mihomo yaml")
	b.add(&fast, "singbox/fast.json", "سطح سریع برای sing-box", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|fast sing-box singbox hiddify json")
	push(fast)

	secure := Section{ID: "secure", Icon: "lock", Title: "سطح امن", Intro: "فقط کانفیگ‌هایی با Reality یا TLS با گواهی قابل‌بررسی؛ هیچ‌کدام allowInsecure ندارند، یعنی بررسی گواهی خاموش نیست و کسی وسط راه نمی‌تواند خودش را جای سرور جا بزند. «امن‌تر» یعنی همین، نه بیشتر: این‌ها کانفیگ رایگان عمومی‌اند و صاحب سرور، مثل هر ارائه‌دهنده‌ی VPN، ترافیکی را که از سرورش بیرون می‌رود می‌بیند؛ برای کار حساس روی هیچ کانفیگ رایگانی حساب نکنید."}
	b.add(&secure, "best/secure_base64.txt", "کانفیگ‌های سطح امن", "معیار: فقط Reality با کلید عمومی و SNI دامنه‌ای، یا TLS با گواهی قابل‌بررسی؛ هر allowInsecure حذف می‌شود.|secure tls reality verified")
	b.add(&secure, "clash/secure.yaml", "سطح امن برای Clash", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|secure clash mihomo yaml")
	b.add(&secure, "singbox/secure.json", "سطح امن برای sing-box", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|secure sing-box singbox hiddify json")
	push(secure)

	light := Section{ID: "light", Icon: "package", Title: "بسته‌ی سبک", Intro: "فقط ۲۰ کانفیگ برتر با سهم متعادل از هر پروتکل؛ برای اینترنت ضعیف، گوشی ضعیف یا وقتی می‌خواهید سریع شروع کنید. اگر یکی کار نکرد، بعدی را امتحان کنید یا سراغ «بهترین کانفیگ‌ها» بروید."}
	b.add(&light, "best/light_base64.txt", "بسته‌ی سبک ۲۰تایی", "معیار: ۲۰ کانفیگ برتر با سهم متعادل پروتکل‌ها و سقف تنوع سرور و زیرشبکه.|light small pack weak")
	b.add(&light, "clash/light.yaml", "بسته‌ی سبک برای Clash", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|light clash mihomo yaml")
	b.add(&light, "singbox/light.json", "بسته‌ی سبک برای sing-box", "شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|light sing-box singbox hiddify json")
	push(light)

	mtproto := Section{ID: "mtproto", Icon: "send", Title: "پروکسی تلگرام", Intro: "پروکسی‌های MTProto که همین حالا با دست‌دهی واقعی تست شده‌اند و بر اساس تأخیر مرتب‌اند؛ با دکمه‌ی اتصال مستقیم در تلگرام فعال می‌شوند و برنامه‌ی دیگری لازم نیست. پروکسی فقط ترافیک تلگرام را می‌برد، نه بقیه‌ی اینترنت را، و صاحب پروکسی می‌تواند فراداده‌ی اتصال، مثل زمان و حجم ترافیک، را ببیند؛ محتوای پیام‌ها همچنان رمزنگاری‌شده‌ی خود تلگرام است."}
	b.add(&mtproto, "mtproto/proxies.txt", "فهرست پروکسی‌های تلگرام", "معیار: دست‌دهی واقعی MTProto در همین اجرا موفق بوده و بر اساس تأخیر مرتب شده‌اند.|telegram mtproto proxy")
	push(mtproto)

	low := Section{ID: "low-ping", Icon: "gauge", Title: "کم‌ترین پینگ", Intro: "مرتب‌شده بر اساس تأخیر از سرورهای گیت‌هاب."}
	b.add(&low, "best/low_ping_base64.txt", "کم‌پینگ‌ترین‌ها", "معیار: کمترین تأخیر اندازه‌گیری‌شده از سرورهای گیت‌هاب، با سقف تنوع تا یک مزرعه فهرست را پر نکند.|low ping latency")
	push(low)

	home := Section{ID: "residential", Icon: "home", Title: "آی‌پی خانگی و تمیز", Intro: "آی‌پی خروجی واقعی هر کانفیگ از داخل تونل خوانده می‌شود. «خانگی» یعنی اینترنت خانگی یا موبایل که هرگز دیتاسنتر نیست و در هیچ لیست سوءاستفاده یا پروکسی نیست (لیست‌های صرفاً اطلاعی مثل نبود reverse DNS آن را کثیف نمی‌کنند). «سخت‌گیرانه» علاوه بر این در لیست‌های عمومی دیتاسنتر و VPN هم نیست، همه‌ی تست‌های AI را رد کرده و در چند تست پشت‌سرهم سالم بوده؛ برای سایت‌هایی که به آی‌پی حساس‌اند اول این را امتحان کنید."}
	b.add(&home, "strict/configs_base64.txt", "سخت‌گیرانه (خانگی + تمیز + همه‌ی تست‌های AI + پایدار)", "strict residential clean ai stable")
	b.add(&home, "residential/configs_base64.txt", "خانگی + تمیز", "residential clean")
	b.add(&home, "clean_ip/clean_configs_base64.txt", "آی‌پی تمیز (شامل دیتاسنتر)", "clean ip datacenter")
	push(home)

	ai := Section{ID: "ai", Icon: "cpu", Title: "مناسب هوش مصنوعی", Intro: "کانفیگ‌هایی که همه‌ی تست‌های ChatGPT، Claude و Gemini را از داخل همان تونل رد کردند و آی‌پی خروجی‌شان تمیز و بدون پرچم سوءاستفاده یا پروکسی است (فقط درخواست ناشناس). تضمینی نیست؛ اگر یکی کار نکرد، بعدی را امتحان کنید."}
	b.add(&ai, "ai/configs_base64.txt", "مناسب ChatGPT / Gemini / Claude", "معیار: هر چهار تست داخل تونل موفق و آی‌پی خروجی شناخته‌شده، تمیز و بدون پرچم سوءاستفاده یا پروکسی.|ai chatgpt gemini claude openai")
	push(ai)

	cdn := Section{ID: "cdn-clean", Icon: "cloud", Title: "آی‌پی تمیز Cloudflare", Intro: "کانفیگ‌های پشت Cloudflare که روی سریع‌ترین آی‌پی‌های Cloudflare تست شده‌اند. بهترین آی‌پی تمیز به اپراتور اینترنت شما بستگی دارد و این اسکن از سرورهای خارج از ایران انجام شده؛ چند آی‌پی را روی اینترنت خودتان امتحان کنید."}
	b.add(&cdn, "cdn_clean/configs_base64.txt", "کانفیگ‌های CDN با آی‌پی تمیز", "معیار: کانفیگ پشت Cloudflare که روی آی‌پی‌های تمیز و سریع Cloudflare با تست واقعی سالم بوده است.|cdn cloudflare clean ip")
	b.add(&cdn, "cdn_clean/ips.txt", "لیست آی‌پی‌های تمیز Cloudflare", "cloudflare ips list")
	push(cdn)

	clients := Section{ID: "clients", Icon: "phone", Title: "پروفایل Clash و sing-box", Intro: "این لینک‌ها را در برنامه به‌عنوان پروفایل (نه اشتراک v2ray) اضافه کنید."}
	b.add(&clients, "clash/best.yaml", "Clash Meta / Mihomo / Clash Verge", "معیار: همان بهترین‌های متعادل، در قالب پروفایل Clash. شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|clash mihomo yaml")
	b.add(&clients, "singbox/best.json", "sing-box / Hiddify / NekoBox", "معیار: همان بهترین‌های متعادل، در قالب پروفایل sing-box. شمارش این قالب ممکن است کمتر از اشتراک باشد: کانفیگ‌هایی که در این قالب جا نمی‌شوند یا اعتبارسنجی باینری واقعی ردشان می‌کند کنار می‌روند و جای خالی از بقیه‌ی واجدهای همان سطح پر می‌شود؛ اگر واجد کافی نباشد، فهرست کوتاه‌تر می‌ماند.|sing-box singbox hiddify json")
	push(clients)

	countries := Section{ID: "countries", Icon: "globe", Title: "بر اساس کشور", Intro: "کشور بر اساس آی‌پی خروجی هر کانفیگ."}
	for _, code := range filesWithSuffix(filepath.Join(b.output, "working", "countries"), "_base64.txt") {
		name := CountryName(code)
		b.add(&countries, "working/countries/"+code+"_base64.txt", name+" ("+code+")", code+" country "+strings.ToLower(code))
		b.add(&countries, "residential/countries/"+code+"_base64.txt", name+" ("+code+") — فقط خانگی", code+" country residential")
	}
	push(countries)

	protocols := Section{ID: "protocols", Icon: "layers", Title: "بر اساس پروتکل", Intro: "کانفیگ‌های سالم هر پروتکل. Hysteria2 و TUIC با sing-box تست می‌شوند."}
	for _, protocol := range filesWithSuffix(filepath.Join(b.output, "working", "protocols"), "_base64.txt") {
		b.add(&protocols, "working/protocols/"+protocol+"_base64.txt", protocol, "protocol "+protocol)
	}
	push(protocols)

	raw := Section{ID: "untested", Icon: "package", Title: "همه‌ی جمع‌آوری‌شده‌ها (تست‌نشده)", Intro: "خروجی خام بدون تست اتصال؛ برای کسانی که خودشان تست می‌کنند."}
	b.add(&raw, "temporary/telegram_all.txt", "همه‌ی کانفیگ‌های تلگرام", "untested telegram all")
	b.add(&raw, "temporary/subscription_all.txt", "همه‌ی کانفیگ‌های اشتراک‌ها", "untested subscription all")
	push(raw)
	return out
}

func (b *builder) commit() error {
	out := filepath.Clean(b.opts.OutDir)
	if out == "." || out == "/" || out == filepath.Clean(b.opts.Root) {
		return fmt.Errorf("refusing to replace %q", out)
	}
	next := out + ".next"
	if err := os.RemoveAll(next); err != nil {
		return err
	}
	for name, content := range b.files {
		target := filepath.Join(next, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(target, content, 0644); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	return os.Rename(next, out)
}

func listDir(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names
}

func filesWithSuffix(dir, suffix string) []string {
	var out []string
	for _, name := range listDir(dir) {
		if strings.HasSuffix(name, suffix) {
			out = append(out, strings.TrimSuffix(name, suffix))
		}
	}
	return out
}

// countConfigs counts configs in a published file: lines of the plain
// sibling for *_base64.txt (or the decoded content), proxies in a Clash or
// sing-box profile, otherwise non-empty lines. -1 when unknown.
func countConfigs(full string, content []byte) int {
	switch {
	case strings.HasSuffix(full, "_base64.txt"):
		if plain, err := os.ReadFile(strings.TrimSuffix(full, "_base64.txt") + ".txt"); err == nil {
			return countLines(plain)
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(content)))
		if err != nil {
			return -1
		}
		return countLines(decoded)
	case strings.HasSuffix(full, ".yaml"):
		count := 0
		inProxies := false
		for _, line := range strings.Split(string(content), "\n") {
			switch {
			case line == "proxies:":
				inProxies = true
			case inProxies && strings.HasPrefix(line, "  - {"):
				count++
			case inProxies && line != "" && !strings.HasPrefix(line, " "):
				inProxies = false
			}
		}
		return count
	case strings.HasSuffix(full, ".json"):
		var doc struct {
			Outbounds []struct {
				Server string `json:"server"`
			} `json:"outbounds"`
		}
		if json.Unmarshal(content, &doc) != nil {
			return -1
		}
		count := 0
		for _, outbound := range doc.Outbounds {
			if outbound.Server != "" {
				count++
			}
		}
		return count
	default:
		return countLines(content)
	}
}

func countLines(content []byte) int {
	count := 0
	for _, line := range bytes.Split(content, []byte("\n")) {
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 && trimmed[0] != '#' {
			count++
		}
	}
	return count
}

// latestGeneratedAt returns the newest generated_at among the JSON files
// the quality phase writes, or zero.
func latestGeneratedAt(output string) time.Time {
	var latest time.Time
	for _, rel := range []string{"clean_ip/clean_ips.json", "residential/ips.json", "ai/status.json", "cdn_clean/ips.json"} {
		file, err := os.Open(filepath.Join(output, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		var doc struct {
			GeneratedAt time.Time `json:"generated_at"`
		}
		err = json.NewDecoder(io.LimitReader(file, 8<<20)).Decode(&doc)
		file.Close()
		if err == nil && doc.GeneratedAt.After(latest) {
			latest = doc.GeneratedAt
		}
	}
	return latest
}

func readCleanIPs(path string, limit int) ([]CleanIP, int) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, 0
	}
	var doc struct {
		IPs []CleanIP `json:"ips"`
	}
	if json.Unmarshal(content, &doc) != nil {
		return nil, 0
	}
	total := len(doc.IPs)
	if len(doc.IPs) > limit {
		doc.IPs = doc.IPs[:limit]
	}
	return doc.IPs, total
}

func readMTProxies(path string, limit int) ([]MTProxyRow, int) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, 0
	}
	var doc struct {
		Proxies []MTProxyRow `json:"proxies"`
	}
	if json.Unmarshal(content, &doc) != nil {
		return nil, 0
	}
	// The table shows different options, not one operator's range:
	// one row per server:port and at most two per /24, backfilled
	// from later proxies. The full list stays in proxies.txt.
	out := make([]MTProxyRow, 0, limit)
	servers := map[string]bool{}
	subnets := map[string]int{}
	for _, proxy := range doc.Proxies {
		if len(out) >= limit {
			break
		}
		server := proxy.Server + ":" + strconv.Itoa(proxy.Port)
		subnet := subnetOf(proxy.Server)
		if servers[server] || (subnet != "" && subnets[subnet] >= 2) {
			continue
		}
		servers[server] = true
		subnets[subnet]++
		out = append(out, proxy)
	}
	return out, len(doc.Proxies)
}

// subnetOf is the /24 (IPv4) or /64 (IPv6) of a literal-IP host, or
// "" for a domain host.
func subnetOf(host string) string {
	ip := net.ParseIP(strings.Trim(strings.TrimSpace(host), "[]"))
	if ip == nil {
		return ""
	}
	if v4 := ip.To4(); v4 != nil {
		return fmt.Sprintf("%d.%d.%d.0/24", v4[0], v4[1], v4[2])
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}

// endpointLabel is the masked host, port and transport/security of a
// config link, so table rows with the same country, protocol and ping
// can still be told apart.
func endpointLabel(link string) string {
	info, err := linkinfo.Parse(link)
	if err != nil || info.Server == "" {
		return "—"
	}
	host := strings.Trim(info.Server, "[]")
	if ip := net.ParseIP(host); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			host = fmt.Sprintf("%d.%d.•.•", v4[0], v4[1])
		} else {
			host = "IPv6"
		}
	} else if parts := strings.Split(host, "."); len(parts) > 2 {
		host = "*." + strings.Join(parts[len(parts)-2:], ".")
	}
	label := host
	if info.Port > 0 {
		label += ":" + strconv.Itoa(info.Port)
	}
	transport := strings.ToLower(info.Network)
	if transport == "" {
		transport = "tcp"
	}
	if security := strings.ToLower(info.Security); security != "" && security != "none" {
		transport += "/" + security
	}
	return label + " · " + transport
}

// readTopConfigs reads output/best/top.json for the top-configs table.
func readTopConfigs(path string, limit int) []TopConfig {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var doc struct {
		Configs []TopConfig `json:"configs"`
	}
	if json.Unmarshal(content, &doc) != nil {
		return nil
	}
	// Second line of defence behind the generator's diversity caps:
	// a stale top.json from before those caps must not render as a
	// table of near-identical rows. One row per server account, per
	// /24 and per shared credential; rows are never backfilled with
	// farm duplicates, so a stale file shows a shorter, honest table
	// until the next publish replaces it with twenty distinct rows.
	out := make([]TopConfig, 0, limit)
	seen := map[string]bool{}
	countries := map[string]int{}
	protocols := map[string]int{}
	for _, c := range doc.Configs {
		if c.Link == "" || len(out) >= limit {
			continue
		}
		keys := []string{"link:" + c.Link}
		if info, err := linkinfo.Parse(c.Link); err == nil {
			keys = append(keys, "server:"+info.ServerKey())
			if subnet := subnetOf(info.Server); subnet != "" {
				keys = append(keys, "subnet:"+subnet)
			}
			credential := info.UUID
			if info.Password != "" {
				credential += ":" + info.Method + ":" + info.Password
			}
			if strings.Trim(credential, ":") != "" {
				keys = append(keys, "credential:"+c.Protocol+"|"+strconv.Itoa(info.Port)+"|"+credential)
			}
		}
		if (c.Country != "" && countries[c.Country] >= 6) || protocols[c.Protocol] >= 8 {
			continue
		}
		duplicate := false
		for _, key := range keys {
			if seen[key] {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		for _, key := range keys {
			seen[key] = true
		}
		countries[c.Country]++
		protocols[c.Protocol]++
		c.Name = CountryName(c.Country)
		c.Endpoint = endpointLabel(c.Link)
		out = append(out, c)
	}
	return out
}
