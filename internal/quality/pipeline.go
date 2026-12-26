package quality

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/health"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/repository"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

// Options configures one pipeline run. Zero values use production defaults;
// tests replace the network-facing pieces.
type Options struct {
	Paths    config.Paths
	Settings domain.CollectorSettings
	Now      time.Time

	Prober          Prober
	ProberName      string
	LookupIP        LookupIPFunc
	LookupHost      LookupHostFunc
	GeoSpacing      time.Duration
	Getenv          func(string) string
	TelegramAPIBase string
	Logf            func(format string, args ...any)
}

// Run executes the quality pipeline over the collected state. Every network
// stage degrades gracefully: a failure is logged and the stage is skipped.
func Run(ctx context.Context, data state.Data, opts Options) (Summary, error) {
	q := opts.Settings.Quality.WithDefaults()
	now := opts.Now.UTC()
	logf := opts.Logf
	if logf == nil {
		logf = log.New(os.Stderr, "quality: ", 0).Printf
	}
	summary := Summary{GeneratedAt: now}
	if !domain.On(q.Enabled) {
		return summary, nil
	}
	stateDir := filepath.Join(opts.Paths.DataDir, "state")
	store, err := OpenStore(filepath.Join(stateDir, "quality.json"))
	if err != nil {
		return summary, err
	}
	intel := OpenIntel(filepath.Join(stateDir, "ipintel.json"))

	// 1. Smart de-duplication of the last 24 hours.
	candidates := Dedup(data.Entries, now.Add(-24*time.Hour))
	summary.Candidates = len(candidates)
	infos := make(map[string]linkinfo.Info, len(candidates))
	currentKeys := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		infos[candidate.Key] = candidate.Info
		currentKeys = append(currentKeys, candidate.Key)
		record := store.Data.Records[candidate.Key]
		if record == nil {
			record = &Record{FirstSeen: candidate.LastSeen}
			store.Data.Records[candidate.Key] = record
		}
		record.Value = candidate.Value
		record.Protocol = candidate.Info.Protocol
		record.Server = candidate.Info.Server
		record.Channels = candidate.Channels
		if candidate.LastSeen.After(record.LastSeen) {
			record.LastSeen = candidate.LastSeen
		}
	}
	store.Prune(now.AddDate(0, 0, -q.History.RetentionDays))
	// Records kept from earlier days still need their parsed form.
	for key, record := range store.Data.Records {
		if _, ok := infos[key]; ok {
			continue
		}
		if info, err := linkinfo.Parse(record.Value); err == nil {
			infos[key] = info
		} else {
			delete(store.Data.Records, key)
		}
	}

	// 2. Real connectivity tests.
	prober := opts.Prober
	summary.Engine = opts.ProberName
	if prober == nil {
		workDir, err := os.MkdirTemp("", "v2collector-xray-")
		if err == nil {
			defer os.RemoveAll(workDir)
		}
		auto, description := NewProber(q.Tester, workDir)
		prober, summary.Engine = auto, description
		if auto.Xray == nil && !auto.Native {
			summary.Notes = append(summary.Notes, "Xray was required (mode=xray) but not found: tests skipped.")
			prober = nil
		}
	}
	logf("test engine: %s", summary.Engine)
	if prober != nil {
		order := SelectForTesting(store, currentKeys, now, q)
		summary.Tests = RunTests(ctx, store, infos, order, prober, q, time.Now)
		logf("tested=%d working=%d unsupported=%d skipped=%d in %s", summary.Tests.Tested, summary.Tests.Working, summary.Tests.Unsupported, summary.Tests.Skipped, summary.Tests.Duration.Round(time.Second))
	}
	for _, record := range store.Data.Records {
		if !record.RemovedAt.IsZero() {
			summary.Removed++
		}
	}

	// 3. Resolve server IPs. Working configs first so a short run still
	// covers what the clean IP and country outputs need.
	maxAge := time.Duration(q.Tester.WorkingMaxAgeHr) * time.Hour
	keys := make([]string, 0, len(store.Data.Records))
	for key := range store.Data.Records {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		wi, wj := store.Data.Records[keys[i]].Working(now, maxAge), store.Data.Records[keys[j]].Working(now, maxAge)
		if wi != wj {
			return wi
		}
		return keys[i] < keys[j]
	})
	lookupIP := opts.LookupIP
	if lookupIP == nil {
		lookupIP = DefaultLookup
	}
	hostSet := map[string]bool{}
	hosts := []string{}
	for _, key := range keys {
		server := store.Data.Records[key].Server
		if !hostSet[server] {
			hostSet[server] = true
			hosts = append(hosts, server)
		}
	}
	resolveCtx, cancelResolve := context.WithTimeout(ctx, 90*time.Second)
	resolved := intel.ResolveHosts(resolveCtx, hosts, lookupIP, 6*time.Hour, now)
	cancelResolve()
	for _, record := range store.Data.Records {
		record.IP = resolved[record.Server]
	}

	// 4. GeoIP with cache.
	if domain.On(q.GeoIP.Enabled) {
		ttl := time.Duration(q.GeoIP.CacheTTLHours) * time.Hour
		seen := map[string]bool{}
		var pending []string
		for _, key := range keys {
			ip := store.Data.Records[key].IP
			if ip == "" || seen[ip] {
				continue
			}
			seen[ip] = true
			if info := intel.Data.IPs[ip]; info != nil && now.Sub(info.GeoCheckedAt) < ttl {
				continue
			}
			pending = append(pending, ip)
		}
		spacing := opts.GeoSpacing
		if spacing == 0 {
			spacing = 4 * time.Second
		}
		client := &GeoClient{Endpoint: q.GeoIP.Endpoint, MaxBatches: q.GeoIP.MaxBatchesPerRun, Spacing: spacing}
		geoCtx, cancelGeo := context.WithTimeout(ctx, 2*time.Minute)
		done, err := client.Lookup(geoCtx, intel, pending, now)
		cancelGeo()
		summary.GeoLookups = done
		if err != nil {
			note := fmt.Sprintf("GeoIP lookup stopped early (%v); %d of %d pending IPs done, the rest continue next run.", err, done, len(pending))
			summary.Notes = append(summary.Notes, note)
			logf("%s", note)
		} else if len(pending) > done {
			summary.Notes = append(summary.Notes, fmt.Sprintf("GeoIP: %d IPs left for the next runs (per-run cap).", len(pending)-done))
		}
	}

	// 5. Clean IP: DNSBL checks for working IPs.
	var zones []string
	if domain.On(q.CleanIP.Enabled) {
		lookupHost := opts.LookupHost
		if lookupHost == nil {
			lookupHost = DefaultLookupHost
		}
		checker := &DNSBLChecker{Zones: q.CleanIP.DNSBL, Timeout: time.Duration(q.CleanIP.TimeoutMillis) * time.Millisecond, Lookup: lookupHost}
		dnsblCtx, cancelDNSBL := context.WithTimeout(ctx, 2*time.Minute)
		zones = checker.WorkingZones(dnsblCtx)
		if len(zones) < len(q.CleanIP.DNSBL) {
			note := fmt.Sprintf("DNSBL: %d of %d zones answered their test entry and were used.", len(zones), len(q.CleanIP.DNSBL))
			summary.Notes = append(summary.Notes, note)
			logf("%s", note)
		}
		if len(zones) > 0 {
			seen := map[string]bool{}
			var ips []string
			for _, key := range keys {
				record := store.Data.Records[key]
				if !record.Working(now, maxAge) || record.IP == "" || seen[record.IP] {
					continue
				}
				seen[record.IP] = true
				ips = append(ips, record.IP)
			}
			summary.DNSBLChecked = checker.CheckAll(dnsblCtx, intel, ips, zones, time.Duration(q.CleanIP.CacheTTLHours)*time.Hour, now, q.CleanIP.MaxChecks)
		}
		cancelDNSBL()
		summary.DNSBLZones = zones
	}

	// 6. Rank and write outputs.
	ranked := rank(store, intel, infos, now, maxAge, len(zones) > 0, now.Add(-24*time.Hour))
	outputs, err := WriteOutputs(opts.Paths.OutputDir, ranked, q, zones, now)
	if err != nil {
		return summary, fmt.Errorf("write quality outputs: %w", err)
	}
	summary.Outputs = outputs
	summary.TopCountries = topCountries(ranked, 8)

	// 7. Channel scoring.
	if domain.On(q.ChannelScoring.Enabled) {
		channels, err := repository.LoadChannels(opts.Paths.ChannelsFile())
		if err != nil {
			logf("channel scoring skipped: %v", err)
		} else {
			scores := ScoreChannels(store, channels)
			disable := ChannelsToDisable(scores, q.ChannelScoring)
			if len(disable) > 0 {
				changed, err := repository.DisableChannels(opts.Paths.ChannelsFile(), disable, disableReason(now, q.ChannelScoring))
				if err != nil {
					logf("auto-disable failed: %v", err)
				}
				summary.Disabled = changed
			}
			disabled := map[string]bool{}
			for _, name := range summary.Disabled {
				disabled[name] = true
			}
			for index := range scores {
				scores[index].Disabled = disabled[scores[index].Name]
			}
			summary.Channels = scores
			if healthStore, err := health.Open(filepath.Join(stateDir, "health.json")); err == nil {
				for _, score := range scores {
					healthStore.SetChannelQuality(score.Name, score.Tested, score.Working, now)
					if disabled[score.Name] {
						healthStore.MarkChannelAutoDisabled(score.Name, now)
					}
				}
				if err := healthStore.Save(); err != nil {
					logf("save channel health: %v", err)
				}
			}
		}
	}

	// 8. Optional Telegram post.
	getenv := opts.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	best := make([]Ranked, 0)
	for _, item := range ranked {
		if item.Working {
			best = append(best, item)
		}
	}
	sortBest(best)
	posted, err := PostTop(ctx, store, best, q.TelegramPost, getenv, opts.TelegramAPIBase, now)
	if err != nil {
		logf("telegram post skipped: %v", err)
		summary.Notes = append(summary.Notes, "Telegram post skipped: "+err.Error())
	}
	summary.Posted = posted

	intel.Prune(now, 30*24*time.Hour)
	if err := store.Save(); err != nil {
		return summary, err
	}
	if err := intel.Save(); err != nil {
		return summary, err
	}
	cleanEntries := cleanTable(ranked, zones)
	if err := WriteReport(filepath.Join(opts.Paths.ReportsDir, "quality.md"), summary, cleanEntries); err != nil {
		return summary, err
	}
	return summary, nil
}

func rank(store *Store, intel *IntelStore, infos map[string]linkinfo.Info, now time.Time, maxAge time.Duration, dnsblAvailable bool, currentSince time.Time) []Ranked {
	ranked := make([]Ranked, 0, len(store.Data.Records))
	for key, record := range store.Data.Records {
		info := infos[key]
		item := Ranked{Key: key, Info: info, Protocol: record.Protocol, IP: record.IP, Working: record.Working(now, maxAge), Current: !record.LastSeen.Before(currentSince)}
		if record.IP != "" {
			if ipInfo := intel.Data.IPs[record.IP]; ipInfo != nil {
				item.IPInfo = ipInfo
				if ipInfo.GeoOK {
					item.Country = ipInfo.Country
				}
			}
		}
		if item.Working {
			item.Latency = record.LatencyMillis()
			if last, ok := record.Last(); ok && last.Millis > 0 {
				item.Latency = last.Millis
			}
			item.Score = record.Score(now)
		}
		item.Clean = item.Working && dnsblAvailable && item.IPInfo != nil && item.IPInfo.GeoOK && !item.IPInfo.Proxy &&
			item.IPInfo.DNSBLComplete && len(item.IPInfo.Listed) == 0
		renamed, err := linkinfo.Rename(record.Value, linkinfo.Remark(item.Country, record.Protocol, item.Latency))
		if err != nil {
			renamed = record.Value
		}
		item.Value = renamed
		ranked = append(ranked, item)
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].Key < ranked[j].Key })
	return ranked
}

func sortBest(items []Ranked) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		if items[i].Latency != items[j].Latency {
			return items[i].Latency < items[j].Latency
		}
		return items[i].Key < items[j].Key
	})
}

func cleanTable(ranked []Ranked, zones []string) []CleanEntry {
	best := map[string]CleanEntry{}
	for _, item := range ranked {
		if !item.Clean {
			continue
		}
		entry, ok := best[item.IP]
		if !ok || item.Latency < entry.LatencyMs {
			best[item.IP] = CleanEntry{IP: item.IP, Country: item.Country, ISP: item.IPInfo.ISP, Hosting: item.IPInfo.Hosting, LatencyMs: item.Latency, DNSBL: zones}
		}
	}
	out := make([]CleanEntry, 0, len(best))
	for _, entry := range best {
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LatencyMs != out[j].LatencyMs {
			return out[i].LatencyMs < out[j].LatencyMs
		}
		return out[i].IP < out[j].IP
	})
	return out
}

func topCountries(ranked []Ranked, limit int) []string {
	counts := map[string]int{}
	for _, item := range ranked {
		if item.Working && item.Country != "" {
			counts[item.Country]++
		}
	}
	countries := make([]string, 0, len(counts))
	for country := range counts {
		countries = append(countries, country)
	}
	sort.Slice(countries, func(i, j int) bool {
		if counts[countries[i]] != counts[countries[j]] {
			return counts[countries[i]] > counts[countries[j]]
		}
		return countries[i] < countries[j]
	})
	if len(countries) > limit {
		countries = countries[:limit]
	}
	out := make([]string, 0, len(countries))
	for _, country := range countries {
		out = append(out, fmt.Sprintf("%s %s (%d)", linkinfo.Flag(country), country, counts[country]))
	}
	return out
}
