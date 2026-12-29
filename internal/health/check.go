package health

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/provider"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/repository"
)

type CheckResult struct {
	Target      string
	Status      Status
	Accepted    int
	HTTPStatus  int
	Error       string
	Quarantined bool
	Reason      string
}

func CheckChannels(ctx context.Context, paths config.Paths, reviveOnly bool, now time.Time) ([]CheckResult, error) {
	channels, err := repository.LoadChannels(paths.ChannelsFile())
	if err != nil {
		return nil, err
	}
	settings, err := repository.LoadCollectorSettings(paths.SettingsFile())
	if err != nil {
		return nil, err
	}
	store, err := Open(filepath.Join(paths.DataDir, "state", "health.json"))
	if err != nil {
		return nil, err
	}
	client, err := fetch.NewClient(publicFetchConfig())
	if err != nil {
		return nil, err
	}
	limiter, err := fetch.NewLimiter(5)
	if err != nil {
		return nil, err
	}
	defer limiter.Close()
	telegram := provider.NewTelegramProvider(client, limiter, settings.Output.KeepUnknown)
	results := make([]CheckResult, 0)
	for _, channel := range channels {
		if !channel.Enabled {
			continue
		}
		if record, ok := store.Channel(channel.Name); ok && ShouldDormant(record, now.UTC(), settings.Discovery.DormantAfterDays) {
			store.MarkChannelDormant(channel.Name, now.UTC())
			continue
		}
		if reviveOnly {
			if record, ok := store.Channel(channel.Name); !ok || (record.Status != StatusInactive && record.Status != StatusNotFound) {
				continue
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		item := telegram.Fetch(ctx, channel)
		status := Classify(item)
		store.UpdateChannel(channel.Name, status, item.Error, now.UTC())
		record, _ := store.Channel(channel.Name)
		quarantined, reason := record.QuarantineReason(now.UTC())
		results = append(results, CheckResult{Target: channel.Name, Status: status, Accepted: item.Accepted, HTTPStatus: item.HTTPStatus, Error: item.Error, Quarantined: quarantined, Reason: reason})
	}
	if err := store.Save(); err != nil {
		return nil, err
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Target < results[j].Target })
	return results, nil
}

func CheckSources(ctx context.Context, paths config.Paths, now time.Time) ([]CheckResult, error) {
	sources, err := repository.LoadSources(paths.SourcesFile())
	if err != nil {
		return nil, err
	}
	settings, err := repository.LoadCollectorSettings(paths.SettingsFile())
	if err != nil {
		return nil, err
	}
	store, err := Open(filepath.Join(paths.DataDir, "state", "health.json"))
	if err != nil {
		return nil, err
	}
	client, err := fetch.NewClient(publicFetchConfig())
	if err != nil {
		return nil, err
	}
	limiter, err := fetch.NewLimiter(10)
	if err != nil {
		return nil, err
	}
	defer limiter.Close()
	subscription := provider.NewSubscriptionProvider(client, limiter, settings.Output.KeepUnknown)
	results := make([]CheckResult, 0)
	for _, source := range sources {
		if !source.Enabled {
			continue
		}
		if record, ok := store.Source(source.URL); ok && ShouldDormant(record, now.UTC(), settings.Discovery.DormantAfterDays) {
			store.MarkSourceDormant(source.URL, now.UTC())
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		item := subscription.Fetch(ctx, source)
		status := Classify(item)
		store.UpdateSource(source.URL, status, item.Error, now.UTC())
		record, _ := store.Source(source.URL)
		quarantined, reason := record.QuarantineReason(now.UTC())
		// Reports name a source by its short ID, never by its URL (many
		// sources are subscription links with a personal token).
		results = append(results, CheckResult{Target: domain.SourceID(source.URL), Status: status, Accepted: item.Accepted, HTTPStatus: item.HTTPStatus, Error: domain.RedactSourceURL(item.Error, source.URL), Quarantined: quarantined, Reason: reason})
	}
	if err := store.Save(); err != nil {
		return nil, err
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Target < results[j].Target })
	return results, nil
}

// Classify maps a fetch result to a health status.
func Classify(result domain.ProviderResult) Status {
	if result.Error != "" {
		if result.HTTPStatus == 404 {
			return StatusNotFound
		}
		return StatusUnknown
	}
	if result.Accepted > 0 {
		return StatusActive
	}
	return StatusInactive
}

func FormatReport(title string, results []CheckResult) string {
	active, inactive, missing, unknown := 0, 0, 0, 0
	for _, result := range results {
		switch result.Status {
		case StatusActive:
			active++
		case StatusInactive:
			inactive++
		case StatusNotFound:
			missing++
		case StatusUnknown:
			unknown++
		}
	}
	report := fmt.Sprintf("# %s\n\n- Checked: %d\n- Active: %d\n- Inactive: %d\n- Not found: %d\n- Unknown errors: %d\n", title, len(results), active, inactive, missing, unknown)
	var quarantined []string
	for _, result := range results {
		if result.Quarantined {
			quarantined = append(quarantined, fmt.Sprintf("- `%s` (%s)", reportTarget(result.Target), domain.RedactSubscriptionTokens(result.Reason)))
		}
	}
	if len(quarantined) > 0 {
		sort.Strings(quarantined)
		report += fmt.Sprintf("\n## Quarantined (%d)\n\nSkipped by the 20-minute scan, probed daily; a successful probe reactivates automatically.\n\n%s\n", len(quarantined), strings.Join(quarantined, "\n"))
	}
	return report
}

// reportTarget is how a report names a checked entry: channels by name,
// anything that is a URL by its short source ID.
func reportTarget(target string) string {
	if strings.Contains(target, "://") {
		return domain.SourceID(target)
	}
	return target
}

// publicFetchConfig is the default fetch configuration restricted to public
// addresses: every URL fetched here may come from a public post.
func publicFetchConfig() fetch.Config {
	cfg := fetch.DefaultConfig()
	cfg.PublicOnly = true
	return cfg
}
