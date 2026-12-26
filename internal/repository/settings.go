package repository

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func LoadCollectorSettings(pathname string) (domain.CollectorSettings, error) {
	var settings domain.CollectorSettings
	data, err := os.ReadFile(pathname)
	if err != nil {
		return settings, fmt.Errorf("read collector settings: %w", err)
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, fmt.Errorf("decode collector settings: %w", err)
	}
	if settings.Version != 1 {
		return settings, fmt.Errorf("unsupported collector settings version: %d", settings.Version)
	}
	if settings.Retention.DailyDays < 1 || settings.Retention.RollingDays < 1 {
		return settings, fmt.Errorf("retention days must be positive")
	}
	d := settings.Discovery
	if d.ChannelFetchBudget < 1 || d.SourceFetchBudget < 1 || d.QualifiedTarget < 1 || d.PromotionSuccessCount < 1 || d.PromotionMinIntervalHrs < 1 || d.CandidateExpiryDays < 1 || d.DormantAfterDays < 1 {
		return settings, fmt.Errorf("invalid discovery policy")
	}
	if err := validateQuality(settings.Quality); err != nil {
		return settings, err
	}
	settings.Quality = settings.Quality.WithDefaults()
	settings.Discovery = settings.Discovery.WithDefaults()
	return settings, nil
}

func LoadGitHubSettings(pathname string) (domain.GitHubSettings, error) {
	var settings domain.GitHubSettings
	data, err := os.ReadFile(pathname)
	if err != nil {
		// If file doesn't exist, return default disabled settings
		if os.IsNotExist(err) {
			return domain.GitHubSettings{Enabled: false}, nil
		}
		return settings, fmt.Errorf("read GitHub settings: %w", err)
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, fmt.Errorf("decode GitHub settings: %w", err)
	}
	if !settings.Enabled {
		return settings, nil
	}

	// Extract repository owner and name from various formats
	repo := strings.TrimSpace(settings.Repository)
	if repo == "" {
		return settings, fmt.Errorf("repository is required")
	}

	// Handle different repository formats
	var owner, name string

	// Format: owner/repository
	if strings.Contains(repo, "/") && !strings.HasPrefix(repo, "http") {
		parts := strings.SplitN(repo, "/", 2)
		if len(parts) == 2 {
			owner = strings.TrimSpace(parts[0])
			name = strings.TrimSpace(parts[1])
		}
	} else if strings.HasPrefix(repo, "http") {
		// Format: https://github.com/owner/repository
		parsed, err := url.Parse(repo)
		if err != nil {
			return settings, fmt.Errorf("invalid repository URL: %w", err)
		}
		pathParts := strings.SplitN(strings.Trim(parsed.Path, "/"), "/", 2)
		if len(pathParts) == 2 {
			owner = strings.TrimSpace(pathParts[0])
			name = strings.TrimSpace(pathParts[1])
		}
	}

	if owner == "" || name == "" {
		return settings, fmt.Errorf("repository must use owner/repository format (e.g., 'owner/repo' or 'https://github.com/owner/repo')")
	}

	if settings.MaxForks < 1 || settings.MaxForks > 100 {
		return settings, fmt.Errorf("max_forks must be between 1 and 100")
	}
	if settings.MaxPages < 1 || settings.MaxPages > 10 {
		return settings, fmt.Errorf("max_pages must be between 1 and 10")
	}
	for _, item := range settings.Paths {
		clean := strings.TrimPrefix(path.Clean("/"+item), "/")
		if clean == "." || strings.HasPrefix(clean, "../") {
			return settings, fmt.Errorf("invalid GitHub path: %q", item)
		}
	}
	return settings, nil
}

func validateQuality(q domain.QualitySettings) error {
	switch q.Tester.Mode {
	case "", "auto", "xray", "native":
	default:
		return fmt.Errorf("quality.tester.mode must be auto, xray or native")
	}
	for _, raw := range q.Tester.ProbeURLs {
		parsed, err := url.Parse(raw)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("invalid quality.tester.probe_urls entry %q", raw)
		}
	}
	if q.Tester.Concurrency > 64 {
		return fmt.Errorf("quality.tester.concurrency must be at most 64")
	}
	if q.Tester.BudgetSeconds > 900 {
		return fmt.Errorf("quality.tester.budget_seconds must be at most 900 to fit the workflow timeout")
	}
	for _, size := range q.BestSizes {
		if size < 1 || size > 5000 {
			return fmt.Errorf("quality.best_sizes values must be between 1 and 5000")
		}
	}
	if q.ChannelScoring.MinWorkingRatio < 0 || q.ChannelScoring.MinWorkingRatio > 1 {
		return fmt.Errorf("quality.channel_scoring.min_working_ratio must be between 0 and 1")
	}
	for _, raw := range q.ExitIP.URLs {
		if parsed, err := url.Parse(raw); err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return fmt.Errorf("invalid quality.exit_ip.urls entry %q (HTTPS required)", raw)
		}
	}
	switch q.AICheck.Scope {
	case "", "clean", "clean_residential", "working":
	default:
		return fmt.Errorf("quality.ai_check.scope must be clean, clean_residential or working")
	}
	if q.AICheck.MaxPerRun > 500 {
		return fmt.Errorf("quality.ai_check.max_per_run must be at most 500")
	}
	if q.AICheck.BudgetSeconds > 300 {
		return fmt.Errorf("quality.ai_check.budget_seconds must be at most 300 to fit the workflow timeout")
	}
	names := map[string]bool{}
	for _, probe := range q.AICheck.Probes {
		parsed, err := url.Parse(probe.URL)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" || strings.TrimSpace(probe.Name) == "" {
			return fmt.Errorf("invalid quality.ai_check.probes entry %q", probe.Name)
		}
		if names[probe.Name] {
			return fmt.Errorf("duplicate quality.ai_check.probes name %q", probe.Name)
		}
		names[probe.Name] = true
		if probe.CountryPattern != "" {
			pattern, err := regexp.Compile(probe.CountryPattern)
			if err != nil || pattern.NumSubexp() < 1 {
				return fmt.Errorf("quality.ai_check.probes %q: country_pattern must be a valid regexp with one capture group", probe.Name)
			}
		}
		switch strings.ToUpper(probe.Method) {
		case "", "GET", "HEAD":
		default:
			return fmt.Errorf("quality.ai_check.probes %q: only GET and HEAD are allowed", probe.Name)
		}
	}
	sum := 0.0
	for protocol, share := range q.BestBalance.MinShare {
		if share < 0 || share > 1 {
			return fmt.Errorf("quality.best_balance.min_share[%q] must be between 0 and 1", protocol)
		}
		sum += share
	}
	if sum > 1 {
		return fmt.Errorf("quality.best_balance.min_share values add up to more than 1")
	}
	for protocol, share := range q.BestBalance.MaxShare {
		if share < 0 || share > 1 {
			return fmt.Errorf("quality.best_balance.max_share[%q] must be between 0 and 1", protocol)
		}
		if minimum := q.BestBalance.MinShare[protocol]; share > 0 && minimum > share {
			return fmt.Errorf("quality.best_balance: min_share[%q] is larger than its max_share", protocol)
		}
	}
	if q.TotalBudgetSeconds > 960 {
		return fmt.Errorf("quality.total_budget_seconds must be at most 960 to fit the workflow timeout")
	}
	c := q.CDNClean
	if c.RangesURL != "" {
		if parsed, err := url.Parse(c.RangesURL); err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return fmt.Errorf("quality.cdn_clean.ranges_url must be an HTTPS URL")
		}
	}
	if c.SampleSize > 2000 {
		return fmt.Errorf("quality.cdn_clean.sample_size must be at most 2000")
	}
	if c.ScanSeconds > 60 {
		return fmt.Errorf("quality.cdn_clean.scan_seconds must be at most 60")
	}
	if c.TestSeconds > 120 {
		return fmt.Errorf("quality.cdn_clean.test_seconds must be at most 120")
	}
	if c.Concurrency > 256 || c.KeepTop > 200 || c.MaxBaseConfigs > 50 || c.VariantsPerConfig > 20 {
		return fmt.Errorf("quality.cdn_clean: concurrency<=256, keep_top<=200, max_base_configs<=50, variants_per_config<=20")
	}
	if c.Port < 0 || c.Port > 65535 {
		return fmt.Errorf("quality.cdn_clean.port is invalid")
	}
	if domain.On(c.Enabled) {
		// The scan and the variant tests share the quality budget; they
		// must fit in it with room left for the connectivity tests.
		effective := q.WithDefaults()
		need := effective.CDNClean.ScanSeconds + effective.CDNClean.TestSeconds + 10
		if need*2 > effective.TotalBudgetSeconds {
			return fmt.Errorf("quality.cdn_clean: scan_seconds + test_seconds (+10s for the range list) = %ds must be at most half of quality.total_budget_seconds (%ds)", need, effective.TotalBudgetSeconds)
		}
	}
	for _, zone := range q.CleanIP.DNSBL {
		if strings.TrimSpace(zone) == "" || strings.ContainsAny(zone, " /:") {
			return fmt.Errorf("invalid DNSBL zone %q", zone)
		}
	}
	return nil
}
