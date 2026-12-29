package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/concurrency"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/health"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/mtproxy"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/output"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/provider"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/report"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/repository"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/userreport"
)

type RunResult struct {
	StartedAt       time.Time
	FinishedAt      time.Time
	NewConfigs      int
	ProviderResults []domain.ProviderResult
	Summary         provider.Summary
	Quality         quality.Summary
	Discovery       DiscoveryStats
	// HeldHTTPProxies counts today's http(s) proxies with credentials that
	// were kept in state but not published (output.publish_http_proxies).
	HeldHTTPProxies int
}

// DiscoveryStats summarizes this run's candidate discovery.
type DiscoveryStats struct {
	NewCandidates     int
	SkippedByCap      int
	ChannelsChecked   int
	SourcesChecked    int
	ChannelsPromoted  []string
	SourcesPromoted   []string
	CodeSearchQuery   string
	CodeSearchResults int
	CodeSearchNote    string
}

// observer adds discovered links to the candidate queue, letting at most
// limit never-seen candidates in per run.
type observer struct {
	store *state.CandidateStore
	now   time.Time
	limit int
	stats *DiscoveryStats
}

func (o *observer) observe(result domain.ProviderResult, origin string) {
	for _, link := range result.Discovered {
		o.add(link, origin)
	}
}

func (o *observer) add(link domain.DiscoveredLink, origin string) {
	// Third-party subscription-panel links (/sub/<token>) never enter the
	// queue: they are personal credentials, not public sources, and the
	// parser skips them as not configs.
	if domain.ContainsSubscriptionToken(link.Value) {
		return
	}
	if !o.store.Known(link.Kind, link.Value) && o.stats.NewCandidates >= o.limit {
		o.stats.SkippedByCap++
		return
	}
	if o.store.Observe(link.Kind, link.Value, origin, o.now) {
		o.stats.NewCandidates++
	}
}

func Collect(ctx context.Context, paths config.Paths, now time.Time) (RunResult, error) {
	result := RunResult{StartedAt: now.UTC()}
	settings, err := repository.LoadCollectorSettings(paths.SettingsFile())
	if err != nil {
		return result, err
	}
	channels, err := repository.LoadChannels(paths.ChannelsFile())
	if err != nil {
		return result, err
	}
	sources, err := repository.LoadSources(paths.SourcesFile())
	if err != nil {
		return result, err
	}
	githubSettings, err := repository.LoadGitHubSettings(paths.GitHubFile())
	if err != nil {
		return result, err
	}
	store, err := state.Open(filepath.Join(paths.DataDir, "state", "configs.json"))
	if err != nil {
		return result, err
	}
	candidates, err := state.OpenCandidates(filepath.Join(paths.DataDir, "state", "candidates.json"))
	if err != nil {
		return result, err
	}
	healthStore, err := health.Open(filepath.Join(paths.DataDir, "state", "health.json"))
	if err != nil {
		return result, err
	}
	// Same filter as purge-nonconfigs, so restored or older state can never
	// bring web/subscription links back as configs (idempotent).
	if dropped, queued, redacted, origins := store.DropNonConfigs(), candidates.DropSubscriptionTokens(), healthStore.RedactErrors(), candidates.HashSourceOrigins(); dropped+queued+redacted+origins > 0 {
		fmt.Fprintf(os.Stderr, "state: dropped %d non-config entries and %d subscription-link candidates, cleaned %d health records, hashed %d source origins\n", dropped, queued, redacted, origins)
	}
	// Quarantine: entries that keep failing (or never yield a working
	// config) are skipped by this scan and probed daily instead; a
	// successful probe reactivates them automatically.
	channels, sources = quarantineFilter(healthStore, channels, sources, now.UTC())
	// Archiving yesterday is bookkeeping: a failure here (for example a
	// restored archive folder that cannot be written) must not stop
	// today's collection. The next run retries the same rollover.
	if err := rollover(store, paths, settings, now.UTC()); err != nil {
		fmt.Fprintln(os.Stderr, "rollover skipped:", err)
	}

	client, err := fetch.NewClient(publicFetchConfig())
	if err != nil {
		return result, err
	}
	telegramLimiter, err := fetch.NewLimiter(5)
	if err != nil {
		return result, err
	}
	defer telegramLimiter.Close()
	sourceLimiter, err := fetch.NewLimiter(10)
	if err != nil {
		return result, err
	}
	defer sourceLimiter.Close()

	runDeadline := RunDeadline(result.StartedAt, os.Getenv)
	// The fetch phase gets a hard end inside the run budget. With 500+
	// subscription sources and no cap, slow hosts pushed the whole run
	// past its schedule (and burned Actions minutes) while the quality
	// phase still had to fit afterwards. Sources the budget cuts off
	// are skipped without a health failure (see fetchSkipped) and the
	// scan order rotates every run so the same tail is not starved.
	fetchCtx, cancelFetch := fetchContext(ctx, runDeadline, time.Now())
	defer cancelFetch()
	channels = rotateByRun(channels, result.StartedAt)
	sources = rotateByRun(sources, result.StartedAt)
	telegramProvider := provider.NewTelegramProvider(client, telegramLimiter, settings.Output.KeepUnknown)
	telegramProvider.SetHistory(settings.Quality.Telegram.ExtraPages, time.Duration(settings.Quality.Telegram.MaxPageAgeHrs)*time.Hour)
	telegramProvider.SetMentions(domain.On(settings.Discovery.Mentions))
	obs := &observer{store: candidates, now: now.UTC(), limit: settings.Discovery.MaxNewCandidatesPerRun, stats: &result.Discovery}
	subscriptionProvider := provider.NewSubscriptionProvider(client, sourceLimiter, settings.Output.KeepUnknown)

	// Use worker pool for concurrent fetching
	// Process channels with concurrency
	channelResults := make([]domain.ProviderResult, 0, len(channels))
	channelMu := &sync.Mutex{}

	channelPool := concurrency.NewWorkerPool(8) // 8 concurrent channel fetches (limiter still caps the rate)
	skippedFetches := 0
	channelPool.Start()
	defer channelPool.Stop()

	for _, channel := range channels {
		if err := ctx.Err(); err != nil {
			channelPool.Stop()
			return result, err
		}

		// Capture channel for closure
		ch := channel
		channelPool.Submit(func() {
			if fetchCtx.Err() != nil {
				channelMu.Lock()
				skippedFetches++
				channelMu.Unlock()
				return
			}
			item := telegramProvider.Fetch(fetchCtx, ch)
			channelMu.Lock()
			defer channelMu.Unlock()
			if fetchSkipped(ctx, fetchCtx, item) {
				skippedFetches++
				return
			}
			channelResults = append(channelResults, item)
		})
	}

	// Wait for all channel fetches to complete
	channelPool.Wait()

	// Workers finish in any order; sort so first-seen attribution and the
	// generated files do not change from run to run for the same input.
	sortResults(channelResults)
	for _, item := range channelResults {
		healthStore.UpdateChannel(domain.NormalizeChannelName(item.SourceURL), health.Classify(item), item.Error, now.UTC())
		result.ProviderResults = append(result.ProviderResults, item)
		// Observations and per-channel folders use the plain channel name,
		// never the URL (which produced output/.../channels/https:/t.me/...).
		channelName := domain.NormalizeChannelName(item.SourceURL)
		result.NewConfigs += addConfigs(store, item, channelName, now.UTC())
		obs.observe(item, "telegram:"+channelName)
	}

	// Process GitHub discovery if enabled
	if githubSettings.Enabled {
		discovery := provider.NewGitHubDiscoverer(client, sourceLimiter)
		// Fork discovery is best effort: a GitHub API hiccup (rate limit,
		// outage) must not throw away the channels already collected.
		discovered, err := discovery.Discover(fetchCtx, githubSettings)
		if err != nil {
			fmt.Fprintln(os.Stderr, "github discovery skipped:", err)
		}
		sources = append(sources, discovered...)
	}

	// Process sources with concurrency
	sourceResults := make([]domain.ProviderResult, 0, len(sources))
	sourceMu := &sync.Mutex{}

	sourcePool := concurrency.NewWorkerPool(20) // 20 concurrent source fetches (limiter still caps the rate)
	sourcePool.Start()
	defer sourcePool.Stop()

	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			sourcePool.Stop()
			return result, err
		}

		// Capture source for closure
		src := source
		sourcePool.Submit(func() {
			if fetchCtx.Err() != nil {
				sourceMu.Lock()
				skippedFetches++
				sourceMu.Unlock()
				return
			}
			item := subscriptionProvider.Fetch(fetchCtx, src)
			sourceMu.Lock()
			defer sourceMu.Unlock()
			if fetchSkipped(ctx, fetchCtx, item) {
				skippedFetches++
				return
			}
			sourceResults = append(sourceResults, item)
		})
	}

	// Wait for all source fetches to complete
	sourcePool.Wait()

	sortResults(sourceResults)
	for _, item := range sourceResults {
		healthStore.UpdateSource(item.SourceURL, health.Classify(item), item.Error, now.UTC())
		result.ProviderResults = append(result.ProviderResults, item)
		// The short source ID (not the URL) tells which source a config came from.
		result.NewConfigs += addConfigs(store, item, domain.SourceID(item.SourceURL), now.UTC())
		obs.observe(item, "source:"+domain.SourceID(item.SourceURL))
	}

	if skippedFetches > 0 {
		fmt.Fprintf(os.Stderr, "fetch: %d channel/source fetches skipped at the fetch budget; they rotate to the front of later runs\n", skippedFetches)
	}
	if err := healthStore.Save(); err != nil {
		fmt.Fprintln(os.Stderr, "health state:", err)
	}

	// Optional GitHub code search for public subscription files (one query
	// per run, rotating; needs a token, skipped without one).
	if search := settings.Discovery.GitHubCodeSearch; search.Enabled {
		token := os.Getenv(search.TokenEnv)
		query := provider.PickQuery(search.Queries, now.UTC())
		result.Discovery.CodeSearchQuery = query
		if token == "" {
			result.Discovery.CodeSearchNote = "skipped: no " + search.TokenEnv
		} else {
			searchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			links, err := (&provider.CodeSearcher{Token: token}).Search(searchCtx, query, search.MaxResults)
			cancel()
			if err != nil {
				result.Discovery.CodeSearchNote = "skipped: " + domain.RedactSubscriptionTokens(err.Error())
			}
			result.Discovery.CodeSearchResults = len(links)
			for _, link := range links {
				obs.add(link, "github-search")
			}
		}
	}

	logPhase("fetch", result.StartedAt)

	// Discovery is optional work: give it a bounded slice of the run so slow
	// candidate hosts can never push the quality phase past the job limit.
	discoveryStart := time.Now()
	if budget := discoveryBudget(runDeadline, settings, time.Now()); budget <= 0 {
		fmt.Fprintln(os.Stderr, "discovery: skipped, not enough run time left")
	} else {
		discoveryCtx, cancelDiscovery := context.WithTimeout(ctx, budget)
		err := validateCandidates(discoveryCtx, candidates, channels, sources, telegramProvider, subscriptionProvider, paths, settings, now.UTC(), &result.Discovery)
		cancelDiscovery()
		if err != nil {
			// Discovery is optional growth work: a promotion file that
			// cannot be written must not throw away the collection
			// already fetched or block publishing and quality.
			fmt.Fprintln(os.Stderr, "discovery: candidate validation failed, continuing:", err)
		}
		if discoveryCtx.Err() != nil && ctx.Err() == nil {
			fmt.Fprintf(os.Stderr, "discovery: stopped at its %s budget; unchecked candidates wait for the next run\n", budget.Round(time.Second))
		}
	}
	logPhase("discovery", discoveryStart)
	if err := candidates.Save(); err != nil {
		fmt.Fprintln(os.Stderr, "candidates state:", err)
	}
	store.Prune(now.UTC().AddDate(0, 0, -settings.Retention.DailyDays))
	store.SetCurrentDay(now.UTC().Format("2006-01-02"))
	if err := store.Save(); err != nil {
		return result, err
	}
	held, err := publish(store.Data(), paths, settings, now.UTC())
	if err != nil {
		return result, err
	}
	result.HeldHTTPProxies = held
	if held > 0 {
		fmt.Fprintf(os.Stderr, "http proxies: %d with credentials held, not published (output.publish_http_proxies=false)\n", held)
	}
	// Telegram MTProto proxies found in the same public posts and sources:
	// live-test each with a real handshake and publish only responders.
	var foundProxies []domain.MTProxy
	for _, item := range result.ProviderResults {
		foundProxies = append(foundProxies, item.MTProxies...)
	}
	// MTProto checks are optional and sit between publishing the
	// snapshot and the quality phase: bound the whole phase so it can
	// never eat the quality reserve. When no budget is left the
	// previously published proxy list stays as it is.
	var proxyStats mtproxy.Stats
	if budget := phaseBudget(runDeadline, time.Now(), maxMTProtoBudget); budget <= 0 {
		fmt.Fprintln(os.Stderr, "mtproto: skipped, not enough run time left; keeping the previous list")
	} else {
		mtprotoCtx, cancelMTProto := context.WithTimeout(ctx, budget)
		// Two public, continuously verified MTProto lists as extra sources.
		// They are fetched through the same public-only client and rate
		// limiter as subscription sources; a failure just skips the list.
		for _, listURL := range mtproxy.PublicLists {
			response, err := client.Get(mtprotoCtx, listURL, sourceLimiter)
			if err != nil {
				fmt.Fprintln(os.Stderr, "mtproto list skipped:", domain.RedactSourceURL(err.Error(), listURL))
				continue
			}
			foundProxies = append(foundProxies, mtproxy.Extract(string(response.Body), "list:"+listURL)...)
		}
		mtprotoStart := time.Now()
		var workingProxies []mtproxy.Tested
		workingProxies, proxyStats = mtproxy.CheckAll(mtprotoCtx, mtproxy.Dedupe(foundProxies), 300, 16)
		cancelMTProto()
		if err := mtproxy.WriteOutput(filepath.Join(paths.OutputDir, "mtproto"), workingProxies, now.UTC()); err != nil {
			fmt.Fprintln(os.Stderr, "mtproto output:", err)
		}
		logPhase("mtproto", mtprotoStart)
	}
	// Phase 2: real connectivity tests, scoring, GeoIP, clean IP and the
	// extra outputs. Failures here never fail the collection itself.
	if summary, err := quality.Run(ctx, store.Data(), quality.Options{Paths: paths, Settings: settings, Now: time.Now().UTC(), MTProto: proxyStats, Deadline: runDeadline}); err != nil {
		fmt.Fprintln(os.Stderr, "quality: skipped:", err)
	} else {
		result.Quality = summary
	}
	pruneGenerated(paths, settings, now.UTC())
	result.Summary = provider.Summarize(result.ProviderResults)
	result.FinishedAt = time.Now().UTC()
	if err := report.Write(paths, report.RunResult{StartedAt: result.StartedAt, FinishedAt: result.FinishedAt, NewConfigs: result.NewConfigs, Requests: result.Summary.Requests, Succeeded: result.Summary.Succeeded, Failed: result.Summary.Failed, Accepted: result.Summary.Accepted, Rejected: result.Summary.Rejected, BytesRead: result.Summary.BytesRead, SkippedWeb: result.Summary.SkippedWeb, HeldHTTPProxies: result.HeldHTTPProxies}, candidates.Data()); err != nil {
		// The outputs are already written; failing the whole job here
		// would also defeat the scheduler's last-success spacing and
		// trigger an extra run.
		fmt.Fprintln(os.Stderr, "report:", err)
	}
	d := result.Discovery
	writeUserReport(paths, result.FinishedAt, result.Quality, result.ProviderResults, &userreport.Discovery{
		NewCandidates: d.NewCandidates, ChannelsChecked: d.ChannelsChecked, SourcesChecked: d.SourcesChecked,
		ChannelsPromoted: d.ChannelsPromoted, SourcesPromoted: d.SourcesPromoted, CodeSearchNote: d.CodeSearchNote,
	})
	return result, nil
}

// OutputDirs are the entries under output/ the current settings produce
// (folders, plus index.json from the quality phase). Anything else there is
// stale and removed by pruneGenerated.
func OutputDirs(settings domain.CollectorSettings) []string {
	keep := []string{"temporary", "mtproto"}
	q := settings.Quality.WithDefaults()
	if !domain.On(q.Enabled) {
		return keep
	}
	// index.json is the machine-readable run summary; pruning it used to
	// delete it right after every run wrote it.
	keep = append(keep, "index.json", "best", "working", "split")
	if domain.On(q.CleanIP.Enabled) {
		keep = append(keep, "clean_ip")
	}
	if domain.On(q.Residential.Enabled) {
		keep = append(keep, "residential")
	}
	if domain.On(q.AICheck.Enabled) {
		keep = append(keep, "ai")
	}
	if domain.On(q.Strict.Enabled) {
		keep = append(keep, "strict")
	}
	if domain.On(q.CDNClean.Enabled) {
		keep = append(keep, "cdn_clean")
	}
	if domain.On(q.ClientFormats.Enabled) {
		keep = append(keep, "clash", "singbox")
	}
	return keep
}

// pruneGenerated keeps generated folders from accumulating: stale output
// folders go, and archive/daily is cut to the retention window on every
// run (not only at the day rollover). It never fails the run.
func pruneGenerated(paths config.Paths, settings domain.CollectorSettings, now time.Time) {
	if removed, err := output.PruneStale(paths.OutputDir, OutputDirs(settings)); err != nil {
		fmt.Fprintln(os.Stderr, "prune output:", err)
	} else if len(removed) > 0 {
		fmt.Fprintln(os.Stderr, "prune output: removed", strings.Join(removed, ", "))
	}
	if err := output.PruneDaily(paths.ArchiveDir, now, settings.Retention.DailyDays); err != nil {
		fmt.Fprintln(os.Stderr, "prune archive:", err)
	}
}

func sortResults(results []domain.ProviderResult) {
	sort.SliceStable(results, func(i, j int) bool { return results[i].SourceURL < results[j].SourceURL })
}

// writeUserReport refreshes reports/README.md from the files that exist
// under output/. Its links point at the public configs repository
// (site.PublicRepository, PUBLIC_REPO), never at this source repository:
// GITHUB_REPOSITORY and GITHUB_REF_NAME name the private repository in
// Actions. It never fails the run.
func writeUserReport(paths config.Paths, now time.Time, summary quality.Summary, providers []domain.ProviderResult, discovery *userreport.Discovery) {
	in := userreport.Input{Root: paths.Root, GeneratedAt: now, Quality: summary, Providers: providers, Discovery: discovery}
	if err := userreport.Write(filepath.Join(paths.ReportsDir, "README.md"), in); err != nil {
		fmt.Fprintln(os.Stderr, "user report:", err)
	}
}

func rollover(store *state.Store, paths config.Paths, settings domain.CollectorSettings, now time.Time) error {
	current := now.Format("2006-01-02")
	previous := store.Data().CurrentDay
	if previous == "" || previous == current {
		return nil
	}
	day, err := time.Parse("2006-01-02", previous)
	if err != nil {
		return fmt.Errorf("invalid saved current day: %w", err)
	}
	if err := output.PublishDaily(paths.ArchiveDir, output.SortedEntries(store.Data()), day, output.SnapshotOptions{KeepUnknown: settings.Output.KeepUnknown, WritePerChannel: settings.Output.WritePerChannel, PublishHTTPProxies: settings.Output.PublishHTTPProxies}); err != nil {
		return err
	}
	return output.PruneDaily(paths.ArchiveDir, now, settings.Retention.DailyDays)
}

func addConfigs(store *state.Store, result domain.ProviderResult, channel string, now time.Time) int {
	if result.Error != "" {
		return 0
	}
	created := 0
	for _, config := range result.Configs {
		if store.Upsert(config, result.SourceKind, channel, now) {
			created++
		}
	}
	return created
}

// publish writes today's snapshot and the rolling archive. It returns how
// many http(s) proxies were held back (0 when publishing them is on).
func publish(data state.Data, paths config.Paths, settings domain.CollectorSettings, now time.Time) (int, error) {
	start, end := output.DayBounds(now)
	entries := state.EntriesForWindow(data, start, end)
	options := output.SnapshotOptions{KeepUnknown: settings.Output.KeepUnknown, WritePerChannel: settings.Output.WritePerChannel, WriteProtocols: true, WriteCombined: true, PublishHTTPProxies: settings.Output.PublishHTTPProxies}
	if err := output.Publish(filepath.Join(paths.OutputDir, "temporary"), entries, start, end, options); err != nil {
		return 0, err
	}
	held := 0
	if !settings.Output.PublishHTTPProxies {
		held = output.HeldHTTPProxies(entries)
	}
	return held, output.PublishRolling(paths.ArchiveDir, output.SortedEntries(data), now, settings.Retention.RollingDays, options)
}

func validateCandidates(ctx context.Context, candidates *state.CandidateStore, channels []domain.Channel, sources []domain.Source, telegram *provider.TelegramProvider, subscription *provider.SubscriptionProvider, paths config.Paths, settings domain.CollectorSettings, now time.Time, stats *DiscoveryStats) error {
	knownChannels := map[string]bool{}
	for _, channel := range channels {
		knownChannels[channel.Name] = true
	}
	knownSources := map[string]bool{}
	for _, source := range sources {
		knownSources[source.URL] = true
	}
	interval := time.Duration(settings.Discovery.PromotionMinIntervalHrs) * time.Hour

	// Process channel candidates with concurrency
	// Bounded per run: the best-scoring candidates first.
	channelCandidates := candidates.Eligible(domain.DiscoveryChannel, now, settings.Discovery.ChannelFetchBudget, settings.Discovery.CandidateExpiryDays)

	// Use worker pool for concurrent candidate validation
	candidatePool := concurrency.NewWorkerPool(8) // 8 concurrent candidate checks
	candidatePool.Start()
	defer candidatePool.Stop()

	var candidateErr error
	var candidateMu sync.Mutex

	for _, candidate := range channelCandidates {
		if ctx.Err() != nil {
			break
		}

		// Capture candidate for closure
		cand := candidate
		candidatePool.Submit(func() {
			candidateMu.Lock()
			known := knownChannels[cand.Value]
			candidateMu.Unlock()
			if known || ctx.Err() != nil {
				return
			}
			item := telegram.Fetch(ctx, domain.Channel{URL: "https://t.me/s/" + cand.Value, Name: cand.Value, Enabled: true})
			if ctx.Err() != nil {
				return // cut off by the budget: not a real failure, do not record it
			}
			candidates.RecordRareYield(cand.ID, rareYield(item))
			status := candidateStatus(item, 1)
			updated := candidates.Result(cand.ID, status, now, settings.Discovery.PromotionSuccessCount, interval)
			candidateMu.Lock()
			stats.ChannelsChecked++
			candidateMu.Unlock()
			if updated.Status == state.CandidatePromoted {
				candidateMu.Lock()
				stats.ChannelsPromoted = append(stats.ChannelsPromoted, cand.Value)
				if err := repository.AddChannel(paths.ChannelsFile(), cand.Value); err != nil {
					candidateErr = err
				}
				knownChannels[cand.Value] = true
				candidateMu.Unlock()
			}
		})
	}

	// Wait for all channel candidate checks to complete
	candidatePool.Wait()

	if candidateErr != nil {
		return candidateErr
	}

	// Process source candidates with concurrency
	sourceCandidates := candidates.Eligible(domain.DiscoverySource, now, settings.Discovery.SourceFetchBudget, settings.Discovery.CandidateExpiryDays)

	sourcePool := concurrency.NewWorkerPool(20) // 20 concurrent source candidate checks
	sourcePool.Start()
	defer sourcePool.Stop()

	var sourceErr error
	var sourceMu sync.Mutex

	for _, candidate := range sourceCandidates {
		if ctx.Err() != nil {
			break
		}

		// Capture candidate for closure
		cand := candidate
		sourcePool.Submit(func() {
			sourceMu.Lock()
			known := knownSources[cand.Value]
			sourceMu.Unlock()
			if known || ctx.Err() != nil {
				return
			}
			item := subscription.Fetch(ctx, domain.Source{URL: cand.Value, Enabled: true, Kind: domain.SourceSubscription, Name: "auto-discovered"})
			if ctx.Err() != nil {
				return
			}
			candidates.RecordRareYield(cand.ID, rareYield(item))
			status := candidateStatus(item, settings.Discovery.SourceMinConfigs)
			updated := candidates.Result(cand.ID, status, now, settings.Discovery.PromotionSuccessCount, interval)
			sourceMu.Lock()
			stats.SourcesChecked++
			sourceMu.Unlock()
			if updated.Status == state.CandidatePromoted {
				sourceMu.Lock()
				stats.SourcesPromoted = append(stats.SourcesPromoted, cand.Value)
				if err := repository.AddSource(paths.SourcesFile(), domain.Source{URL: cand.Value, Enabled: true, Name: "auto-discovered", Kind: domain.SourceSubscription}); err != nil {
					sourceErr = err
				}
				knownSources[cand.Value] = true
				sourceMu.Unlock()
			}
		})
	}

	// Wait for all source candidate checks to complete
	sourcePool.Wait()

	if sourceErr != nil {
		return sourceErr
	}

	// Prune expired candidates to prevent state file from growing indefinitely
	candidates.Prune(now.AddDate(0, 0, -settings.Discovery.CandidateExpiryDays*2), settings.Discovery.CandidateExpiryDays)

	return nil
}

// rareYield counts scarce-protocol configs in one candidate fetch.
func rareYield(result domain.ProviderResult) int {
	count := 0
	for _, config := range result.Configs {
		switch config.Protocol {
		case domain.ProtocolTrojan, domain.ProtocolHysteria2, domain.ProtocolTUIC:
			count++
		}
	}
	return count
}

// candidateStatus judges one candidate fetch: it qualifies only when it
// really yields at least minConfigs valid configs.
func candidateStatus(result domain.ProviderResult, minConfigs int) state.CandidateStatus {
	if result.Error != "" {
		if result.HTTPStatus == 404 {
			return state.CandidateNotFound
		}
		return state.CandidateUnknown
	}
	if minConfigs < 1 {
		minConfigs = 1
	}
	if result.Accepted >= minConfigs {
		return state.CandidateQualified
	}
	return state.CandidateNoConfig
}

// Quality runs only the phase 2 pipeline on the saved state (no collection).
func Quality(ctx context.Context, paths config.Paths, now time.Time) (quality.Summary, error) {
	settings, err := repository.LoadCollectorSettings(paths.SettingsFile())
	if err != nil {
		return quality.Summary{}, err
	}
	store, err := state.Open(filepath.Join(paths.DataDir, "state", "configs.json"))
	if err != nil {
		return quality.Summary{}, err
	}
	summary, err := quality.Run(ctx, store.Data(), quality.Options{Paths: paths, Settings: settings, Now: now.UTC()})
	if err == nil {
		writeUserReport(paths, time.Now().UTC(), summary, nil, nil)
	}
	return summary, err
}

// publicFetchConfig is the default fetch configuration restricted to public
// addresses: every URL fetched here may come from a public post.
func publicFetchConfig() fetch.Config {
	cfg := fetch.DefaultConfig()
	cfg.PublicOnly = true
	// One retry is enough for a scan that repeats every 20 minutes: a
	// dead source used to cost three 25s attempts plus limiter waits,
	// which is what stretched the fetch phase (and the Actions bill).
	cfg.Retries = 1
	return cfg
}

// quarantineFilter drops quarantined channels and sources from this run's
// scan unless their daily probe is due. Disabled entries pass through;
// the providers already skip them.
func quarantineFilter(store *health.Store, channels []domain.Channel, sources []domain.Source, now time.Time) ([]domain.Channel, []domain.Source) {
	keptChannels := channels[:0]
	for _, channel := range channels {
		if record, ok := store.Channel(channel.Name); ok && channel.Enabled && record.SkipScan(now) {
			_, reason := record.QuarantineReason(now.UTC())
			fmt.Fprintf(os.Stderr, "quarantine: skipping channel %s (%s)\n", channel.Name, reason)
			continue
		}
		keptChannels = append(keptChannels, channel)
	}
	keptSources := sources[:0]
	for _, source := range sources {
		if record, ok := store.Source(source.URL); ok && source.Enabled && record.SkipScan(now) {
			_, reason := record.QuarantineReason(now.UTC())
			fmt.Fprintf(os.Stderr, "quarantine: skipping source %s (%s)\n", domain.SourceID(source.URL), reason)
			continue
		}
		keptSources = append(keptSources, source)
	}
	return keptChannels, keptSources
}

// RunDeadline reads V2C_RUN_BUDGET_SECONDS, the wall time the workflow step
// allows for the whole collect run. Zero (unset or invalid) means no limit.
func RunDeadline(start time.Time, getenv func(string) string) time.Time {
	seconds, err := strconv.Atoi(strings.TrimSpace(getenv("V2C_RUN_BUDGET_SECONDS")))
	if err != nil || seconds <= 0 {
		return time.Time{}
	}
	return start.Add(time.Duration(seconds) * time.Second)
}

// maxDiscoveryBudget caps candidate validation in every run.
const maxDiscoveryBudget = 150 * time.Second

// qualityReserve is the run time kept for MTProto checks, the quality
// phase (which shrinks its own network budget to fit) and writing outputs.
// Runs show the quality phase needs about 8 minutes.
const qualityReserve = 9 * time.Minute

// discoveryBudget is how long candidate validation may run: at most
// maxDiscoveryBudget, and only the time left after qualityReserve before
// the run deadline.
func discoveryBudget(deadline time.Time, _ domain.CollectorSettings, now time.Time) time.Duration {
	if deadline.IsZero() {
		return maxDiscoveryBudget
	}
	left := deadline.Sub(now) - qualityReserve
	if left < 20*time.Second {
		return 0
	}
	if left > maxDiscoveryBudget {
		return maxDiscoveryBudget
	}
	return left
}

// maxMTProtoBudget caps the optional MTProto phase in every run.
const maxMTProtoBudget = 2 * time.Minute

// fetchContext bounds the channel/source fetch phase so it ends
// qualityReserve before the run deadline, leaving room for discovery
// (which shrinks itself) and the quality phase. Without a run deadline
// the parent context is used unchanged. At least one minute of fetching
// is always allowed, so a slow state load cannot starve the scan.
func fetchContext(ctx context.Context, deadline, now time.Time) (context.Context, context.CancelFunc) {
	if deadline.IsZero() {
		return ctx, func() {}
	}
	end := deadline.Add(-qualityReserve)
	if min := now.Add(time.Minute); end.Before(min) {
		end = min
	}
	return context.WithDeadline(ctx, end)
}

// phaseBudget is how long an optional phase (MTProto) may run: at most
// cap, and only the time left after qualityReserve before the deadline.
// Zero means skip the phase. Without a deadline the cap applies.
func phaseBudget(deadline, now time.Time, cap time.Duration) time.Duration {
	if deadline.IsZero() {
		return cap
	}
	left := deadline.Sub(now) - qualityReserve
	if left < 15*time.Second {
		return 0
	}
	if left > cap {
		return cap
	}
	return left
}

// fetchSkipped reports whether a fetch result was cut off by the fetch
// budget rather than by the source itself. Budget-cut results must not
// update health: counting them as failures would quarantine healthy
// sources after five busy runs.
func fetchSkipped(parent, fetchCtx context.Context, item domain.ProviderResult) bool {
	return item.Error != "" && fetchCtx.Err() != nil && parent.Err() == nil
}

// rotateByRun rotates a scan list by a run-dependent offset so that
// when the fetch budget cuts the scan short, a different slice is left
// for the next run instead of the same tail every time. The offset
// steps by a prime so consecutive 20-minute runs start far apart.
func rotateByRun[T any](items []T, startedAt time.Time) []T {
	if len(items) < 2 {
		return items
	}
	slot := startedAt.Unix() / 1200 // one slot per scheduled run
	offset := int((slot * 97) % int64(len(items)))
	if offset < 0 {
		offset += len(items)
	}
	if offset == 0 {
		return items
	}
	out := make([]T, 0, len(items))
	out = append(out, items[offset:]...)
	out = append(out, items[:offset]...)
	return out
}

func logPhase(name string, start time.Time) {
	fmt.Fprintf(os.Stderr, "phase: %s took %s\n", name, time.Since(start).Round(time.Second))
}
