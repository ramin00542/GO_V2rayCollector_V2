package domain

// QualitySettings controls the phase 2 pipeline that runs after collection:
// real connectivity tests, scoring, GeoIP, clean IP checks and the extra
// outputs (best lists, split files, client formats). Every field has a safe
// default, so an existing collector.json without a "quality" block keeps
// working unchanged.
type QualitySettings struct {
	// Enabled is a pointer so that a missing block means "enabled with
	// defaults" while an explicit false turns the whole phase off.
	Enabled        *bool                 `json:"enabled,omitempty"`
	Tester         TesterSettings        `json:"tester"`
	History        HistorySettings       `json:"history"`
	BestSizes      []int                 `json:"best_sizes,omitempty"`
	GeoIP          GeoIPSettings         `json:"geoip"`
	CleanIP        CleanIPSettings       `json:"clean_ip"`
	ChannelScoring ChannelScoringPolicy  `json:"channel_scoring"`
	ClientFormats  ClientFormatSettings  `json:"client_formats"`
	TelegramPost   TelegramPostSettings  `json:"telegram_post"`
	Telegram       TelegramFetchSettings `json:"telegram"`
	ExitIP         ExitIPSettings        `json:"exit_ip"`
	Residential    ResidentialSettings   `json:"residential"`
	AICheck        AICheckSettings       `json:"ai_check"`
	LowPingSize    int                   `json:"low_ping_size,omitempty"`
	// BestBalance keeps one protocol (usually Shadowsocks) from filling
	// the best_N lists and the Clash / sing-box profiles.
	BestBalance BalanceSettings `json:"best_balance"`
	// TotalBudgetSeconds bounds all network stages of the quality phase
	// together (tests, IP lookups, DNSBL, AI checks, CDN scan), so the
	// collect job always finishes within its workflow timeout. Outputs are
	// still written when it runs out.
	TotalBudgetSeconds int `json:"total_budget_seconds,omitempty"`
	// CDNClean scans Cloudflare IPs and rewrites working CDN-fronted
	// configs to the fastest ones.
	CDNClean CDNCleanSettings `json:"cdn_clean"`
	// IPLists are public datacenter / VPN range lists that override
	// ip-api.com when it calls a hosting or VPN range residential.
	IPLists IPListSettings `json:"ip_lists"`
	// Strict is the hardest tier: residential, clean, AI-ready and stable.
	Strict StrictSettings `json:"strict"`
	// RiskCheck asks proxycheck.io for the connection type, VPN/proxy
	// flags and a 0-100 risk score of strict-tier candidate exit IPs.
	RiskCheck RiskCheckSettings `json:"risk_check"`
}

// RiskCheckSettings controls the per-IP risk lookup used by the strict
// tier. Without an API key proxycheck.io allows about 100 lookups a day, so
// only strict candidates are looked up, results are cached, and a daily cap
// is kept. A free key (env KeyEnv) raises the daily cap.
type RiskCheckSettings struct {
	Enabled       *bool  `json:"enabled,omitempty"`
	Endpoint      string `json:"endpoint,omitempty"`
	KeyEnv        string `json:"key_env,omitempty"`
	MaxPerRun     int    `json:"max_per_run,omitempty"`
	DailyLimit    int    `json:"daily_limit,omitempty"`
	DailyLimitKey int    `json:"daily_limit_with_key,omitempty"`
	MaxRisk       int    `json:"max_risk,omitempty"`
	CacheTTLHours int    `json:"cache_ttl_hours,omitempty"`
	// AllowedTypes are proxycheck.io connection types accepted as a home
	// or mobile line (default Residential, Wireless).
	AllowedTypes   []string `json:"allowed_types,omitempty"`
	TimeoutSeconds int      `json:"timeout_seconds,omitempty"`
}

// IPListSettings points at public CIDR lists (one range per line, '#'
// comments allowed). An IP in a datacenter list is never residential; an IP
// in a VPN list is flagged. A list that cannot be downloaded is skipped and
// the strict tier stays empty for that run.
type IPListSettings struct {
	Enabled        *bool    `json:"enabled,omitempty"`
	DatacenterURLs []string `json:"datacenter_urls,omitempty"`
	VPNURLs        []string `json:"vpn_urls,omitempty"`
	TimeoutSeconds int      `json:"timeout_seconds,omitempty"`
}

// StrictSettings controls output/strict: configs whose exit IP passes every
// check (residential by ip-api and the range lists, no DNSBL listing, every
// AI probe ok) and whose recent tests were stable.
type StrictSettings struct {
	Enabled *bool `json:"enabled,omitempty"`
	// MinTests is how many tests a config needs; the last MinTests must
	// all have passed.
	MinTests int `json:"min_tests,omitempty"`
	// MinSuccessRate over the kept history (0-1).
	MinSuccessRate float64 `json:"min_success_rate,omitempty"`
}

// DefaultDatacenterLists and DefaultVPNLists are X4BNet/lists_vpn ranges,
// updated daily.
var (
	DefaultDatacenterLists = []string{"https://raw.githubusercontent.com/X4BNet/lists_vpn/main/output/datacenter/ipv4.txt"}
	DefaultVPNLists        = []string{"https://raw.githubusercontent.com/X4BNet/lists_vpn/main/output/vpn/ipv4.txt"}
)

// BalanceSettings reserves a minimum share of each best list for some
// protocols and caps others. Shares are fractions of the list size (0-1),
// keyed by short protocol name: vless, vmess, trojan, ss, hysteria2, tuic.
type BalanceSettings struct {
	Enabled  *bool              `json:"enabled,omitempty"`
	MinShare map[string]float64 `json:"min_share,omitempty"`
	MaxShare map[string]float64 `json:"max_share,omitempty"`
}

// CDNCleanSettings controls the Cloudflare clean-IP scanner.
type CDNCleanSettings struct {
	Enabled *bool `json:"enabled,omitempty"`
	// RangesURL lists Cloudflare IPv4 ranges (one CIDR per line); a built-in
	// copy is used when it cannot be fetched.
	RangesURL string `json:"ranges_url,omitempty"`
	// SampleSize is how many random IPs are scanned (max 2000).
	SampleSize int `json:"sample_size,omitempty"`
	// SNI is the server name sent in the TLS handshake (a Cloudflare
	// fronted host).
	SNI            string `json:"sni,omitempty"`
	Port           int    `json:"port,omitempty"`
	Concurrency    int    `json:"concurrency,omitempty"`
	TimeoutMillis  int    `json:"timeout_ms,omitempty"`
	ScanSeconds    int    `json:"scan_seconds,omitempty"` // max 60
	KeepTop        int    `json:"keep_top,omitempty"`
	MaxBaseConfigs int    `json:"max_base_configs,omitempty"`
	// VariantsPerConfig is how many clean IPs each base config is tried with.
	VariantsPerConfig int `json:"variants_per_config,omitempty"`
	TestSeconds       int `json:"test_seconds,omitempty"`
}

// ExitIPSettings controls exit IP detection: after a config passes its
// connectivity test, one extra request through the same tunnel reads the
// real exit address (which may differ from the server or CDN address).
type ExitIPSettings struct {
	Enabled        *bool    `json:"enabled,omitempty"`
	URLs           []string `json:"urls,omitempty"`
	TimeoutSeconds int      `json:"timeout_seconds,omitempty"`
	MaxPerRun      int      `json:"max_per_run,omitempty"`
	CacheTTLHours  int      `json:"cache_ttl_hours,omitempty"`
}

// ResidentialSettings controls the residential / datacenter / flagged
// classification of exit IPs and the output/residential files.
type ResidentialSettings struct {
	Enabled *bool `json:"enabled,omitempty"`
	// DatacenterKeywords (case-insensitive, matched in ISP, org and AS)
	// classify an IP as datacenter even without ip-api's hosting flag.
	DatacenterKeywords []string `json:"datacenter_keywords,omitempty"`
	// RequireDNSBL keeps an IP out of the residential output until every
	// answering DNSBL zone was checked (when at least one zone answers).
	RequireDNSBL *bool `json:"require_dnsbl,omitempty"`
}

// AIProbe is one anonymous request that reveals whether an AI service
// accepts the exit IP's region. No credentials are ever sent.
type AIProbe struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Method string `json:"method,omitempty"` // GET (default) or HEAD
	// TraceLoc parses "loc=XX" from a Cloudflare /cdn-cgi/trace body; the
	// probe is ok unless the country is in BlockedCountries.
	TraceLoc bool `json:"trace_loc,omitempty"`
	// CountryPattern is a regular expression whose first group captures the
	// country (alpha-2 or alpha-3) the service detected in its page; the
	// probe is ok unless it is in BlockedCountries.
	CountryPattern   string   `json:"country_pattern,omitempty"`
	BlockedCountries []string `json:"blocked_countries,omitempty"`
	OKStatus         []int    `json:"ok_status,omitempty"`
	BlockedStatus    []int    `json:"blocked_status,omitempty"`
	// OKContains / BlockedContains match the body or the Location header.
	OKContains      []string `json:"ok_contains,omitempty"`
	BlockedContains []string `json:"blocked_contains,omitempty"`
	// BlockedHeaders marks the probe blocked when a response header
	// contains the value (case-insensitive), e.g. cf-mitigated: challenge,
	// which Cloudflare sends when it puts the IP behind a bot challenge.
	BlockedHeaders map[string]string `json:"blocked_headers,omitempty"`
}

// AICheckSettings controls the AI-readiness check that runs through the
// best working, unflagged tunnels (residential first).
type AICheckSettings struct {
	Enabled        *bool     `json:"enabled,omitempty"`
	Scope          string    `json:"scope,omitempty"` // clean (default), clean_residential or working
	MaxPerRun      int       `json:"max_per_run,omitempty"`
	Concurrency    int       `json:"concurrency,omitempty"`
	TimeoutSeconds int       `json:"timeout_seconds,omitempty"`
	BudgetSeconds  int       `json:"budget_seconds,omitempty"`
	CacheTTLHours  int       `json:"cache_ttl_hours,omitempty"`
	MinOK          int       `json:"min_ok,omitempty"`
	Probes         []AIProbe `json:"probes,omitempty"`
}

// DefaultAIBlockedCountries are regions the major AI services are known not
// to serve. Override per probe with blocked_countries.
var DefaultAIBlockedCountries = []string{"IR", "CN", "HK", "MO", "RU", "KP", "SY", "CU", "BY"}

// DefaultAIBlockedCountries3 is the same list as alpha-3 codes (Gemini
// reports the detected country this way).
var DefaultAIBlockedCountries3 = []string{"IRN", "CHN", "HKG", "MAC", "RUS", "PRK", "SYR", "CUB", "BLR"}

// DefaultDatacenterKeywords mark an ISP/org/AS name as a hosting provider
// even when ip-api.com does not set its hosting flag.
var DefaultDatacenterKeywords = []string{
	"hosting", "host ", "gthost", "datacamp", "data center", "datacenter", "data centre", "cloud", "server", "vps",
	"dedicated", "colocation", "colo ", "virtual machine", "amazon", "aws", "google llc", "microsoft", "azure",
	"digitalocean", "linode", "akamai", "ovh", "hetzner", "contabo", "vultr", "choopa", "leaseweb", "m247",
	"oracle", "alibaba", "tencent", "cloudflare", "fastly", "zenlayer", "cdn77", "datapacket", "g-core", "gcore",
	"stark industries", "aeza", "pq hosting", "hostinger", "ionos", "scaleway", "upcloud", "kamatera", "racknerd",
	"buyvm", "frantech", "psychz", "quadranet", "dedipath", "sharktech", "servers.com", "multacom", "packethub",
	"hostkey", "selectel", "timeweb", "aruba", "netcup", "worldstream", "i3d", "tzulo", "clouvider", "cdn",
	// IP leasing brokers and VPS networks seen labelled residential in
	// the published lists (December 2026).
	"ipxo", "oneprovider", "private layer", "nekobyte", "readyidc",
}

// DefaultAIProbes are anonymous, credential-free region checks.
func DefaultAIProbes() []AIProbe {
	return []AIProbe{
		{Name: "chatgpt", URL: "https://chatgpt.com/cdn-cgi/trace", TraceLoc: true},
		{Name: "openai_api", URL: "https://api.openai.com/v1/models", OKStatus: []int{401}, BlockedContains: []string{"unsupported_country"}},
		{Name: "claude", URL: "https://claude.ai/cdn-cgi/trace", TraceLoc: true},
		{Name: "gemini", URL: "https://gemini.google.com/", CountryPattern: `,2,1,200,"([A-Z]{3})"`, BlockedCountries: append([]string(nil), DefaultAIBlockedCountries3...)},
	}
}

type TesterSettings struct {
	// Mode is "auto" (Xray when available, otherwise the built-in Go
	// dialers), "xray" (Xray only) or "native" (built-in dialers only).
	Mode     string `json:"mode,omitempty"`
	XrayPath string `json:"xray_path,omitempty"`
	// SingBoxPath is the sing-box binary used for Hysteria2 and TUIC
	// (default: $SING_BOX_PATH, then sing-box on PATH; absent = untested).
	SingBoxPath     string   `json:"sing_box_path,omitempty"`
	ProbeURLs       []string `json:"probe_urls,omitempty"`
	Concurrency     int      `json:"concurrency,omitempty"`
	TimeoutSeconds  int      `json:"timeout_seconds,omitempty"`
	BudgetSeconds   int      `json:"budget_seconds,omitempty"`
	MaxTestsPerRun  int      `json:"max_tests_per_run,omitempty"`
	WorkingMaxAgeHr int      `json:"working_max_age_hours,omitempty"`
}

type HistorySettings struct {
	Size                int `json:"size,omitempty"`
	RemoveAfterFailures int `json:"remove_after_failures,omitempty"`
	RetestRemovedHours  int `json:"retest_removed_after_hours,omitempty"`
	RetentionDays       int `json:"retention_days,omitempty"`
}

type GeoIPSettings struct {
	Enabled          *bool  `json:"enabled,omitempty"`
	Endpoint         string `json:"endpoint,omitempty"`
	CacheTTLHours    int    `json:"cache_ttl_hours,omitempty"`
	MaxBatchesPerRun int    `json:"max_batches_per_run,omitempty"`
	// AllowInsecureHTTP permits a plain http:// endpoint. The GeoIP answers
	// (country, hosting/proxy flags) steer the clean/strict lists, so an
	// on-path attacker could rewrite them; HTTPS is used whenever the
	// endpoint supports it and HTTP is refused unless this is set. The
	// ip-api.com free tier is HTTP-only, which is why the bundled
	// config/collector.json opts in explicitly.
	AllowInsecureHTTP bool `json:"allow_insecure_http,omitempty"`
	// APIKeyEnv names the environment variable that holds an ip-api Pro
	// key. When it is set, the lookup switches to the HTTPS Pro endpoint
	// (https://pro.ip-api.com/batch) and the plain HTTP opt-in is ignored;
	// without a key the keyless free endpoint is used as configured.
	APIKeyEnv string `json:"api_key_env,omitempty"`
}

type CleanIPSettings struct {
	Enabled       *bool    `json:"enabled,omitempty"`
	DNSBL         []string `json:"dnsbl,omitempty"`
	TimeoutMillis int      `json:"timeout_ms,omitempty"`
	CacheTTLHours int      `json:"cache_ttl_hours,omitempty"`
	MaxChecks     int      `json:"max_checks_per_run,omitempty"`
}

type ChannelScoringPolicy struct {
	Enabled         *bool   `json:"enabled,omitempty"`
	MinSamples      int     `json:"min_samples,omitempty"`
	MinWorkingRatio float64 `json:"min_working_ratio,omitempty"`
	AutoDisable     bool    `json:"auto_disable"`
}

type ClientFormatSettings struct {
	Enabled    *bool `json:"enabled,omitempty"`
	MaxProxies int   `json:"max_proxies,omitempty"`
	// ClashPath is the mihomo/clash binary used to validate the Clash
	// profiles before publishing (default: $MIHOMO_PATH, $CLASH_PATH,
	// then mihomo/clash-meta/clash on PATH; absent = publish unvalidated).
	ClashPath string `json:"clash_path,omitempty"`
}

type TelegramPostSettings struct {
	Enabled          bool `json:"enabled"`
	Top              int  `json:"top,omitempty"`
	MinIntervalHours int  `json:"min_interval_hours,omitempty"`
}

// TelegramFetchSettings controls optional extra history pages read from the
// public t.me/s web preview with ?before=.
type TelegramFetchSettings struct {
	ExtraPages    int `json:"extra_pages"`
	MaxPageAgeHrs int `json:"max_page_age_hours,omitempty"`
}

// On reports whether an optional switch is enabled, treating nil as true.
func On(flag *bool) bool { return flag == nil || *flag }

// WithDefaults returns a copy with every unset value filled in.
func (q QualitySettings) WithDefaults() QualitySettings {
	t := &q.Tester
	if t.Mode == "" {
		t.Mode = "auto"
	}
	if len(t.ProbeURLs) == 0 {
		t.ProbeURLs = []string{"https://www.gstatic.com/generate_204", "https://cp.cloudflare.com/generate_204"}
	}
	if t.Concurrency <= 0 {
		t.Concurrency = 16
	}
	if t.TimeoutSeconds <= 0 {
		t.TimeoutSeconds = 8
	}
	if t.BudgetSeconds <= 0 {
		t.BudgetSeconds = 600
	}
	if t.MaxTestsPerRun <= 0 {
		t.MaxTestsPerRun = 3000
	}
	if t.WorkingMaxAgeHr <= 0 {
		t.WorkingMaxAgeHr = 24
	}
	h := &q.History
	if h.Size <= 0 {
		h.Size = 10
	}
	if h.RemoveAfterFailures <= 0 {
		h.RemoveAfterFailures = 3
	}
	if h.RetestRemovedHours <= 0 {
		h.RetestRemovedHours = 24
	}
	if h.RetentionDays <= 0 {
		h.RetentionDays = 7
	}
	if len(q.BestSizes) == 0 {
		q.BestSizes = []int{50, 200}
	}
	g := &q.GeoIP
	if g.Endpoint == "" {
		g.Endpoint = "http://ip-api.com/batch"
	}
	if g.CacheTTLHours <= 0 {
		g.CacheTTLHours = 168
	}
	if g.MaxBatchesPerRun <= 0 {
		g.MaxBatchesPerRun = 16
	}
	c := &q.CleanIP
	if len(c.DNSBL) == 0 {
		// Only zones whose terms allow automated queries without
		// registration or an API key. SpamRATS, Barracuda, Abusix and
		// Spamhaus public mirrors require a key/registered resolver
		// and forbid shared-hosting query sources (CI runners), so
		// they are deliberately not defaults.
		c.DNSBL = []string{"bl.spamcop.net", "psbl.surriel.com", "bl.blocklist.de", "bl.0spam.org", "dnsbl.spfbl.net", "dnsbl.dronebl.org", "tor.dan.me.uk", "ips.backscatterer.org"}
	}
	if c.TimeoutMillis <= 0 {
		c.TimeoutMillis = 1500
	}
	if c.CacheTTLHours <= 0 {
		c.CacheTTLHours = 24
	}
	if c.MaxChecks <= 0 {
		c.MaxChecks = 900
	}
	s := &q.ChannelScoring
	if s.MinSamples <= 0 {
		s.MinSamples = 30
	}
	if s.MinWorkingRatio <= 0 {
		s.MinWorkingRatio = 0.02
	}
	if q.ClientFormats.MaxProxies <= 0 {
		q.ClientFormats.MaxProxies = 200
	}
	if q.TelegramPost.Top <= 0 {
		q.TelegramPost.Top = 10
	}
	if q.TelegramPost.MinIntervalHours <= 0 {
		q.TelegramPost.MinIntervalHours = 6
	}
	if q.Telegram.ExtraPages < 0 {
		q.Telegram.ExtraPages = 0
	}
	if q.Telegram.ExtraPages > 3 {
		q.Telegram.ExtraPages = 3
	}
	if q.Telegram.MaxPageAgeHrs <= 0 {
		q.Telegram.MaxPageAgeHrs = 24
	}
	e := &q.ExitIP
	if len(e.URLs) == 0 {
		e.URLs = []string{"https://www.cloudflare.com/cdn-cgi/trace", "https://api.ipify.org"}
	}
	if e.TimeoutSeconds <= 0 {
		e.TimeoutSeconds = 6
	}
	if e.MaxPerRun <= 0 {
		e.MaxPerRun = 1400
	}
	if e.CacheTTLHours <= 0 {
		e.CacheTTLHours = 12
	}
	if len(q.Residential.DatacenterKeywords) == 0 {
		q.Residential.DatacenterKeywords = append([]string(nil), DefaultDatacenterKeywords...)
	}
	a := &q.AICheck
	if a.Scope == "" {
		a.Scope = "clean"
	}
	if a.MaxPerRun <= 0 {
		a.MaxPerRun = 180
	}
	if a.Concurrency <= 0 {
		a.Concurrency = 8
	}
	if a.TimeoutSeconds <= 0 {
		a.TimeoutSeconds = 10
	}
	if a.BudgetSeconds <= 0 {
		a.BudgetSeconds = 150
	}
	if a.CacheTTLHours <= 0 {
		a.CacheTTLHours = 12
	}
	if len(a.Probes) == 0 {
		a.Probes = DefaultAIProbes()
	}
	if a.MinOK <= 0 {
		a.MinOK = 2
	}
	if a.MinOK > len(a.Probes) {
		a.MinOK = len(a.Probes)
	}
	for index := range a.Probes {
		if a.Probes[index].TraceLoc && len(a.Probes[index].BlockedCountries) == 0 {
			a.Probes[index].BlockedCountries = append([]string(nil), DefaultAIBlockedCountries...)
		}
	}
	if q.LowPingSize <= 0 {
		q.LowPingSize = 100
	}
	b := &q.BestBalance
	if b.MinShare == nil {
		b.MinShare = map[string]float64{"vless": 0.25, "vmess": 0.15, "trojan": 0.15}
	}
	if b.MaxShare == nil {
		b.MaxShare = map[string]float64{"ss": 0.4}
	}
	if q.TotalBudgetSeconds <= 0 {
		q.TotalBudgetSeconds = 900
	}
	d := &q.CDNClean
	if d.RangesURL == "" {
		d.RangesURL = "https://www.cloudflare.com/ips-v4"
	}
	if d.SampleSize <= 0 {
		d.SampleSize = 800
	}
	if d.SNI == "" {
		d.SNI = "speed.cloudflare.com"
	}
	if d.Port <= 0 {
		d.Port = 443
	}
	if d.Concurrency <= 0 {
		d.Concurrency = 64
	}
	if d.TimeoutMillis <= 0 {
		d.TimeoutMillis = 1500
	}
	if d.ScanSeconds <= 0 {
		d.ScanSeconds = 30
	}
	if d.KeepTop <= 0 {
		d.KeepTop = 20
	}
	if d.MaxBaseConfigs <= 0 {
		d.MaxBaseConfigs = 8
	}
	if d.VariantsPerConfig <= 0 {
		d.VariantsPerConfig = 5
	}
	if d.TestSeconds <= 0 {
		d.TestSeconds = 60
	}
	l := &q.IPLists
	if len(l.DatacenterURLs) == 0 {
		l.DatacenterURLs = append([]string(nil), DefaultDatacenterLists...)
	}
	if len(l.VPNURLs) == 0 {
		l.VPNURLs = append([]string(nil), DefaultVPNLists...)
	}
	if l.TimeoutSeconds <= 0 {
		l.TimeoutSeconds = 20
	}
	st := &q.Strict
	if st.MinTests <= 0 {
		st.MinTests = 3
	}
	if st.MinSuccessRate <= 0 || st.MinSuccessRate > 1 {
		st.MinSuccessRate = 0.9
	}
	r := &q.RiskCheck
	if r.Endpoint == "" {
		r.Endpoint = "https://proxycheck.io/v2/"
	}
	if r.KeyEnv == "" {
		r.KeyEnv = "PROXYCHECK_API_KEY"
	}
	if r.MaxPerRun <= 0 {
		r.MaxPerRun = 10
	}
	if r.DailyLimit <= 0 {
		r.DailyLimit = 90
	}
	if r.DailyLimitKey <= 0 {
		r.DailyLimitKey = 900
	}
	if r.MaxRisk <= 0 {
		r.MaxRisk = 33
	}
	if r.CacheTTLHours <= 0 {
		r.CacheTTLHours = 72
	}
	if len(r.AllowedTypes) == 0 {
		r.AllowedTypes = []string{"Residential", "Wireless"}
	}
	if r.TimeoutSeconds <= 0 {
		r.TimeoutSeconds = 20
	}
	return q
}
