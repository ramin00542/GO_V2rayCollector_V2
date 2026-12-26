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
}

type TesterSettings struct {
	// Mode is "auto" (Xray when available, otherwise the built-in Go
	// dialers), "xray" (Xray only) or "native" (built-in dialers only).
	Mode            string   `json:"mode,omitempty"`
	XrayPath        string   `json:"xray_path,omitempty"`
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
		t.BudgetSeconds = 480
	}
	if t.MaxTestsPerRun <= 0 {
		t.MaxTestsPerRun = 800
	}
	if t.WorkingMaxAgeHr <= 0 {
		t.WorkingMaxAgeHr = 6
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
		g.MaxBatchesPerRun = 10
	}
	c := &q.CleanIP
	if len(c.DNSBL) == 0 {
		c.DNSBL = []string{"bl.spamcop.net", "psbl.surriel.com", "dnsbl.dronebl.org", "b.barracudacentral.org"}
	}
	if c.TimeoutMillis <= 0 {
		c.TimeoutMillis = 1500
	}
	if c.CacheTTLHours <= 0 {
		c.CacheTTLHours = 24
	}
	if c.MaxChecks <= 0 {
		c.MaxChecks = 500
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
	return q
}
