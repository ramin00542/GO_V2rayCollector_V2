package domain

import "time"

type SourceKind string

const (
	SourceTelegram     SourceKind = "telegram"
	SourceSubscription SourceKind = "subscription"
	SourceGitHubFork   SourceKind = "github_fork"
)

type Channel struct {
	URL     string
	Name    string
	Enabled bool
	Note    string
}

type Source struct {
	URL     string     `json:"url"`
	Enabled bool       `json:"enabled"`
	Name    string     `json:"name,omitempty"`
	Kind    SourceKind `json:"kind"`
}

type Retention struct {
	DailyDays   int `json:"daily_days"`
	RollingDays int `json:"rolling_days"`
}

type OutputPolicy struct {
	KeepUnknown     bool `json:"keep_unknown"`
	WritePerChannel bool `json:"write_per_channel"`
	// PublishHTTPProxies writes http.txt/https.txt (user:pass@host:port
	// proxies). Off by default: such proxies are kept in state but held
	// back from every published file until the owner turns this on.
	PublishHTTPProxies bool `json:"publish_http_proxies"`
}

type DiscoveryPolicy struct {
	ChannelFetchBudget      int `json:"channel_candidate_fetch_budget"`
	SourceFetchBudget       int `json:"source_candidate_fetch_budget"`
	QualifiedTarget         int `json:"qualified_target"`
	PromotionSuccessCount   int `json:"promotion_success_count"`
	PromotionMinIntervalHrs int `json:"promotion_min_interval_hours"`
	CandidateExpiryDays     int `json:"candidate_expiry_days"`
	DormantAfterDays        int `json:"dormant_after_days"`
	// MaxNewCandidatesPerRun caps how many never-seen candidates one run may
	// add to the queue (0 = 500).
	MaxNewCandidatesPerRun int `json:"max_new_candidates_per_run,omitempty"`
	// SourceMinConfigs is how many valid configs a candidate subscription
	// must return to count as a success (0 = 3).
	SourceMinConfigs int `json:"source_min_configs,omitempty"`
	// Mentions turns plain @channel mentions in posts into channel candidates.
	Mentions         *bool              `json:"mentions,omitempty"`
	GitHubCodeSearch CodeSearchSettings `json:"github_code_search"`
}

// CodeSearchSettings controls the optional GitHub code search for public
// subscription files. It needs a token (GITHUB_TOKEN in Actions) and is
// skipped without one. One query runs per collection, in rotation.
type CodeSearchSettings struct {
	Enabled    bool     `json:"enabled"`
	Queries    []string `json:"queries,omitempty"`
	MaxResults int      `json:"max_results,omitempty"`
	TokenEnv   string   `json:"token_env,omitempty"`
}

// DefaultCodeSearchQueries are used when none are configured.
var DefaultCodeSearchQueries = []string{
	"vless reality extension:txt",
	"vmess vless trojan extension:txt path:sub",
	"vless trojan filename:sub",
	"vless hysteria2 extension:txt",
}

// WithDefaults fills the optional discovery values.
func (d DiscoveryPolicy) WithDefaults() DiscoveryPolicy {
	if d.MaxNewCandidatesPerRun <= 0 {
		d.MaxNewCandidatesPerRun = 500
	}
	if d.SourceMinConfigs <= 0 {
		d.SourceMinConfigs = 3
	}
	c := &d.GitHubCodeSearch
	if len(c.Queries) == 0 {
		c.Queries = append([]string(nil), DefaultCodeSearchQueries...)
	}
	if c.MaxResults <= 0 {
		c.MaxResults = 30
	}
	if c.MaxResults > 100 {
		c.MaxResults = 100
	}
	if c.TokenEnv == "" {
		c.TokenEnv = "GITHUB_TOKEN"
	}
	return d
}

type CollectorSettings struct {
	Version   int             `json:"version"`
	Retention Retention       `json:"retention"`
	Output    OutputPolicy    `json:"output"`
	Discovery DiscoveryPolicy `json:"discovery"`
	Quality   QualitySettings `json:"quality"`
}

type GitHubSettings struct {
	Enabled    bool     `json:"enabled"`
	Repository string   `json:"repository"`
	MaxForks   int      `json:"max_forks"`
	MaxPages   int      `json:"max_pages"`
	Paths      []string `json:"paths"`
}

type ConfigRecord struct {
	Value       string
	Protocol    Protocol
	Fingerprint string
	Sources     []SourceKind
	Channels    []string
	FirstSeenAt time.Time
	LastSeenAt  time.Time
}

type ParsedConfig struct {
	Value       string
	Protocol    Protocol
	Canonical   string
	Fingerprint string
}

type ProviderResult struct {
	SourceURL  string
	SourceKind SourceKind
	HTTPStatus int
	BytesRead  int
	Extracted  int
	Accepted   int
	Rejected   int
	// SkippedWeb counts http(s) web/subscription links that were skipped
	// as not configs (never the links themselves).
	SkippedWeb int
	Configs    []ParsedConfig
	Error      string
	Discovered []DiscoveredLink
	MTProxies  []MTProxy
}

type DiscoveryKind string

const (
	DiscoveryChannel DiscoveryKind = "channel"
	DiscoverySource  DiscoveryKind = "source"
)

type DiscoveredLink struct {
	Kind  DiscoveryKind
	Value string
}
