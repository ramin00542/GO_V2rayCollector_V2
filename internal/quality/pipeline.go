package quality

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/cdnscan"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/health"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/mtproxy"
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
	// Deadline, when set, is the wall time the whole collect run must end
	// by; the network budget shrinks so outputs are still written in time.
	Deadline time.Time
	// CDNScanner and CDNHTTPClient replace the Cloudflare scan's network
	// access in tests.
	// MTProto carries this run's Telegram proxy test counts for the report.
	MTProto       mtproxy.Stats
	CDNScanner    *cdnscan.Scanner
	CDNHTTPClient *http.Client
	// ListHTTPClient downloads the IP range lists (tests replace it).
	ListHTTPClient *http.Client
	// RiskHTTPClient talks to proxycheck.io (tests replace it).
	RiskHTTPClient *http.Client
	// GeoHTTPClient talks to the GeoIP endpoint (tests replace it).
	GeoHTTPClient *http.Client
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
	summary := Summary{GeneratedAt: now, MTProto: opts.MTProto}
	if !domain.On(q.Enabled) {
		return summary, nil
	}
	// One deadline for every network stage: whatever is left when it runs
	// out is skipped, and the outputs are still written from what is known.
	netBudget := NetBudget(time.Duration(q.TotalBudgetSeconds)*time.Second, opts.Deadline, time.Now())
	if netBudget < time.Duration(q.TotalBudgetSeconds)*time.Second {
		logf("network budget cut to %s to finish before the run deadline", netBudget.Round(time.Second))
	}
	netCtx, cancelNet := context.WithTimeout(ctx, netBudget)
	defer cancelNet()
	stateDir := filepath.Join(opts.Paths.DataDir, "state")
	store, err := OpenStore(filepath.Join(stateDir, "quality.json"))
	if err != nil {
		return summary, err
	}
	if dropped := store.DropNonConfigs(); dropped > 0 {
		logf("dropped %d non-config records (web or subscription links)", dropped)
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
		if auto.Xray == nil && !auto.Native && auto.SingBox == nil {
			summary.Notes = append(summary.Notes, "Xray was required (mode=xray) but not found: tests skipped.")
			prober = nil
		}
	}
	logf("test engine: %s", summary.Engine)
	if prober != nil {
		testable := Probeable
		if typed, ok := prober.(interface{ Testable(domain.Protocol) bool }); ok {
			testable = typed.Testable
		}
		order := SelectForTestingWith(store, currentKeys, now, q, testable)
		var plan *ExitPlan
		if domain.On(q.ExitIP.Enabled) {
			plan = &ExitPlan{
				Detector: &ExitDetector{URLs: q.ExitIP.URLs, Timeout: time.Duration(q.ExitIP.TimeoutSeconds) * time.Second},
				Budget:   q.ExitIP.MaxPerRun,
				TTL:      time.Duration(q.ExitIP.CacheTTLHours) * time.Hour,
			}
		}
		summary.Tests = RunTestsWithExit(netCtx, store, infos, order, prober, q, time.Now, plan)
		logf("tested=%d working=%d unsupported=%d skipped=%d exit_ip=%d/%d in %s", summary.Tests.Tested, summary.Tests.Working, summary.Tests.Unsupported, summary.Tests.Skipped, summary.Tests.ExitFound, summary.Tests.ExitChecked, summary.Tests.Duration.Round(time.Second))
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
	resolveCtx, cancelResolve := context.WithTimeout(netCtx, 90*time.Second)
	resolved := intel.ResolveHosts(resolveCtx, hosts, lookupIP, 6*time.Hour, now)
	cancelResolve()
	for _, record := range store.Data.Records {
		record.IP = resolved[record.Server]
	}

	// 4. GeoIP with cache.
	if domain.On(q.GeoIP.Enabled) {
		getenv := opts.Getenv
		if getenv == nil {
			getenv = os.Getenv
		}
		geoEndpoint, geoKey, geoErr := ResolveGeoEndpoint(q.GeoIP, getenv)
		if geoErr != nil {
			note := fmt.Sprintf("GeoIP skipped: %v", geoErr)
			summary.Notes = append(summary.Notes, note)
			logf("%s", note)
		} else {
			if geoKey != "" {
				note := fmt.Sprintf("GeoIP: using the HTTPS Pro endpoint (key from %s)", q.GeoIP.APIKeyEnv)
				summary.Notes = append(summary.Notes, note)
				logf("%s", note)
			}
			ttl := time.Duration(q.GeoIP.CacheTTLHours) * time.Hour
			seen := map[string]bool{}
			var pending []string
			addPending := func(ip string) {
				if ip == "" || seen[ip] {
					return
				}
				seen[ip] = true
				if info := intel.Data.IPs[ip]; info != nil && now.Sub(info.GeoCheckedAt) < ttl && info.GeoV >= geoFieldsVersion {
					return
				}
				pending = append(pending, ip)
			}
			// Exit IPs of working configs first: they decide country,
			// residential class and the AI check.
			for _, key := range keys {
				if record := store.Data.Records[key]; record.Working(now, maxAge) {
					addPending(record.ExitIP)
				}
			}
			for _, key := range keys {
				addPending(store.Data.Records[key].IP)
			}
			spacing := opts.GeoSpacing
			if spacing == 0 {
				spacing = 4 * time.Second
			}
			client := &GeoClient{Endpoint: geoEndpoint, Key: geoKey, AllowInsecureHTTP: q.GeoIP.AllowInsecureHTTP, MaxBatches: q.GeoIP.MaxBatchesPerRun, Spacing: spacing, HTTP: opts.GeoHTTPClient}
			geoCtx, cancelGeo := context.WithTimeout(netCtx, 2*time.Minute)
			done, err := client.Lookup(geoCtx, intel, pending, now)
			cancelGeo()
			summary.GeoLookups = done
			if err != nil {
				note := fmt.Sprintf("GeoIP lookup stopped early (%s); %d of %d pending IPs done, the rest continue next run.", redactKey(err.Error(), geoKey), done, len(pending))
				summary.Notes = append(summary.Notes, note)
				logf("%s", note)
			} else if len(pending) > done {
				summary.Notes = append(summary.Notes, fmt.Sprintf("GeoIP: %d IPs left for the next runs (per-run cap).", len(pending)-done))
			}
		}
	}

	// 4b. Public datacenter / VPN range lists: ip-api calls many VPS and
	// VPN ranges residential, which strict sites reject.
	var lists *IPLists
	if domain.On(q.IPLists.Enabled) {
		listCtx, cancelLists := context.WithTimeout(netCtx, time.Duration(q.IPLists.TimeoutSeconds)*time.Second)
		client := opts.ListHTTPClient
		datacenter, errDC := FetchRanges(listCtx, client, q.IPLists.DatacenterURLs)
		vpn, errVPN := FetchRanges(listCtx, client, q.IPLists.VPNURLs)
		cancelLists()
		if errDC != nil || errVPN != nil {
			note := fmt.Sprintf("IP range lists unavailable (datacenter: %v, vpn: %v); classification uses ip-api only and the strict list is empty this run.", errDC, errVPN)
			summary.Notes = append(summary.Notes, note)
			logf("%s", note)
		} else {
			lists = &IPLists{Datacenter: datacenter, VPN: vpn}
			inDC, inVPN := lists.Annotate(intel)
			summary.ListDatacenter, summary.ListVPN = inDC, inVPN
			logf("ip lists: datacenter=%d ranges (%d cached IPs), vpn=%d ranges (%d cached IPs)", datacenter.Len(), inDC, vpn.Len(), inVPN)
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
		dnsblCtx, cancelDNSBL := context.WithTimeout(netCtx, 2*time.Minute)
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
				ip := record.ReputationIP()
				if !record.Working(now, maxAge) || ip == "" || seen[ip] {
					continue
				}
				seen[ip] = true
				ips = append(ips, ip)
			}
			summary.DNSBLChecked = checker.CheckAll(dnsblCtx, intel, ips, zones, time.Duration(q.CleanIP.CacheTTLHours)*time.Hour, now, q.CleanIP.MaxChecks)
		}
		cancelDNSBL()
		summary.DNSBLZones = zones
	}

	// 5b. AI-readiness through the best unflagged tunnels.
	if domain.On(q.AICheck.Enabled) {
		if tunnel, ok := prober.(TunnelProber); ok && prober != nil {
			selected := selectForAI(store, intel, now, maxAge, q.AICheck, q.Residential.DatacenterKeywords)
			if len(selected) > 0 {
				summary.AI = RunAIChecks(netCtx, store, infos, selected, tunnel, q.AICheck, now)
				logf("ai check: planned=%d checked=%d ok=%d blocked=%d unknown=%d failed=%d skipped=%d", summary.AI.Planned, summary.AI.Checked, summary.AI.OK, summary.AI.Blocked, summary.AI.Unknown, summary.AI.Failed, summary.AI.Skipped)
			}
		} else {
			summary.Notes = append(summary.Notes, "AI check skipped: the test engine cannot keep a tunnel open.")
		}
	}

	// 6. Rank and write outputs.
	ranked := rank(store, intel, infos, now, maxAge, len(zones) > 0, lists.Loaded(), now.Add(-24*time.Hour), q)

	// 6b. proxycheck.io verdict for strict candidates only (small free
	// quota), then rank again when any verdict changed.
	if r := q.RiskCheck; domain.On(q.Strict.Enabled) && domain.On(r.Enabled) {
		getenv := opts.Getenv
		if getenv == nil {
			getenv = os.Getenv
		}
		key := strings.TrimSpace(getenv(r.KeyEnv))
		ttl := time.Duration(r.CacheTTLHours) * time.Hour
		seen := map[string]bool{}
		var pendingRisk []string
		for _, item := range ranked {
			if item.StrictBase && item.ExitIP != "" && !seen[item.ExitIP] && !RiskFresh(item.IPInfo, ttl, now) {
				seen[item.ExitIP] = true
				pendingRisk = append(pendingRisk, item.ExitIP)
			}
		}
		sort.Strings(pendingRisk)
		budget := riskBudget(intel, r, key != "", now)
		if len(pendingRisk) > budget {
			summary.RiskNote = fmt.Sprintf("%d candidates wait for quota", len(pendingRisk)-budget)
			pendingRisk = pendingRisk[:budget]
		}
		if len(pendingRisk) > 0 {
			client := &RiskClient{Endpoint: r.Endpoint, Key: key, HTTP: opts.RiskHTTPClient}
			// One small request after the network stages: it has its own
			// short timeout (inside the write margin) rather than netCtx,
			// which is usually spent by now — but it must still end
			// before the run deadline, not extend the run past it.
			riskTimeout := time.Duration(r.TimeoutSeconds) * time.Second
			if !opts.Deadline.IsZero() {
				if left := time.Until(opts.Deadline) - 30*time.Second; left < riskTimeout {
					riskTimeout = left
				}
			}
			if riskTimeout <= 0 {
				summary.RiskNote = "skipped: run deadline too close"
				pendingRisk = nil
			}
			riskCtx, cancelRisk := context.WithTimeout(ctx, riskTimeout)
			done, err := 0, error(nil)
			if len(pendingRisk) > 0 {
				done, err = client.Lookup(riskCtx, intel, pendingRisk, now)
				if err == nil {
					intel.Data.RiskQuota.Used += len(pendingRisk)
				}
			}
			cancelRisk()
			summary.RiskChecked = done
			if err != nil {
				summary.RiskNote = "stopped: " + redactKey(err.Error(), key)
				summary.Notes = append(summary.Notes, "proxycheck.io lookup failed ("+summary.RiskNote+"); strict keeps the cached verdicts.")
			}
			if done > 0 {
				ranked = rank(store, intel, infos, now, maxAge, len(zones) > 0, lists.Loaded(), now.Add(-24*time.Hour), q)
			}
		}
		logf("risk check: candidates=%d looked_up=%d quota_used_today=%d key=%t %s", len(seen), summary.RiskChecked, intel.Data.RiskQuota.Used, key != "", summary.RiskNote)
	}
	outputs, err := WriteOutputs(opts.Paths.OutputDir, ranked, q, zones, now)
	if err != nil {
		return summary, fmt.Errorf("write quality outputs: %w", err)
	}
	summary.Outputs = outputs
	// Persist test history and IP intelligence now, before the optional
	// CDN scan and channel scoring: if the job is killed in those
	// stages, the next run must not retest everything from scratch
	// (that retest is what burns the next run's minutes). Neither
	// stage below mutates these stores; only a Telegram post does,
	// and that re-saves at the end.
	intel.Prune(now, 30*24*time.Hour)
	if err := store.Save(); err != nil {
		return summary, err
	}
	if err := intel.Save(); err != nil {
		return summary, err
	}
	summary.TopCountries = topCountries(ranked, 8)

	// 6b. Cloudflare clean IPs and CDN config variants (bounded; skipped
	// when the shared network budget is already spent, keeping the last
	// published files).
	if domain.On(q.CDNClean.Enabled) {
		if netCtx.Err() != nil {
			summary.Notes = append(summary.Notes, "CDN clean-IP scan skipped: the quality time budget was used up.")
		} else {
			bestWorking := make([]Ranked, 0)
			for _, item := range ranked {
				if item.Working {
					bestWorking = append(bestWorking, item)
				}
			}
			sortBest(bestWorking)
			cdnOpts := CDNOptions{Settings: q.CDNClean, Prober: prober, Probers: q.Tester.Concurrency, Now: now}
			if opts.CDNScanner != nil {
				cdnOpts.Scanner = opts.CDNScanner
			}
			if opts.CDNHTTPClient != nil {
				cdnOpts.HTTPClient = opts.CDNHTTPClient
			}
			stats, err := RunCDNClean(netCtx, opts.Paths.OutputDir, bestWorking, cdnOpts)
			summary.CDN = stats
			if err != nil {
				logf("cdn clean: %v", err)
			}
			logf("cdn clean: sampled=%d clean=%d bases=%d variants=%d working=%d in %s", stats.Sampled, stats.Clean, stats.Bases, stats.Variants, stats.Working, stats.Duration.Round(time.Second))
			if stats.RangesNote != "" {
				summary.Notes = append(summary.Notes, stats.RangesNote)
			}
		}
	}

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
	postCtx, cancelPost := context.WithTimeout(ctx, 30*time.Second)
	posted, err := PostTop(postCtx, store, best, q.TelegramPost, getenv, opts.TelegramAPIBase, now)
	cancelPost()
	if err != nil {
		logf("telegram post skipped: %v", err)
		summary.Notes = append(summary.Notes, "Telegram post skipped: "+err.Error())
	}
	summary.Posted = posted

	if posted {
		// Only LastTelegramPost changed since the early save.
		if err := store.Save(); err != nil {
			return summary, err
		}
	}
	cleanEntries := cleanTable(ranked, zones)
	if err := WriteReport(filepath.Join(opts.Paths.ReportsDir, "quality.md"), summary, cleanEntries); err != nil {
		return summary, err
	}
	return summary, nil
}

func rank(store *Store, intel *IntelStore, infos map[string]linkinfo.Info, now time.Time, maxAge time.Duration, dnsblAvailable, listsLoaded bool, currentSince time.Time, q domain.QualitySettings) []Ranked {
	ranked := make([]Ranked, 0, len(store.Data.Records))
	aiTTL := time.Duration(q.AICheck.CacheTTLHours) * time.Hour
	exitTTL := 2 * time.Duration(q.ExitIP.CacheTTLHours) * time.Hour
	requireDNSBL := dnsblAvailable && domain.On(q.Residential.RequireDNSBL)
	for key, record := range store.Data.Records {
		info := infos[key]
		item := Ranked{Key: key, Info: info, Protocol: record.Protocol, IP: record.IP, Working: record.Working(now, maxAge), Current: !record.LastSeen.Before(currentSince), Class: ClassUnknown}
		exitKnown := item.Working && record.ExitIP != "" && now.Sub(record.ExitAt) <= exitTTL
		reputationIP := record.IP
		if exitKnown {
			reputationIP = record.ExitIP
			item.ExitIP = record.ExitIP
		}
		item.ReputationIP = reputationIP
		if reputationIP != "" {
			if ipInfo := intel.Data.IPs[reputationIP]; ipInfo != nil {
				item.IPInfo = ipInfo
				if ipInfo.GeoOK {
					item.Country = ipInfo.Country
				}
			}
		}
		if item.Country == "" && exitKnown {
			item.Country = record.ExitLoc
		}
		if item.Working {
			item.Latency = record.LatencyMillis()
			if last, ok := record.Last(); ok && last.Millis > 0 {
				item.Latency = last.Millis
			}
			item.Score = record.Score(now)
		}
		// Clean: no abuse/proxy DNSBL listing (advisory listings are
		// reported, not dirty), not proxy/VPN flagged. Hosting is
		// allowed here and marked; the residential tier is stricter.
		item.Clean = item.Working && dnsblAvailable && item.IPInfo != nil && item.IPInfo.GeoOK && !item.IPInfo.Proxy &&
			!item.IPInfo.InVPNList && item.IPInfo.DNSBLComplete && !item.IPInfo.FlaggedListing() &&
			!item.IPInfo.RiskVPN && !item.IPInfo.RiskProxy && item.IPInfo.RiskAttacks == 0
		if exitKnown {
			item.Class = Classify(item.IPInfo, q.Residential.DatacenterKeywords...)
			// Residential clean: residential class (never datacenter,
			// never abuse/proxy-flagged) and, when DNSBL is required,
			// a complete check with no abuse/proxy listing.
			item.Residential = domain.On(q.Residential.Enabled) && item.Class == ClassResidential &&
				(!requireDNSBL || (item.IPInfo.DNSBLComplete && !item.IPInfo.FlaggedListing()))
		}
		// AI-ready is strict: every probe ok through the tunnel, a
		// known exit IP, a clean (unflagged) reputation and a known
		// class. A datacenter exit may pass only when it is clean;
		// flagged or unknown exits never carry the AI tag.
		item.AIOK = item.Working && record.AIStatus == AIOK && now.Sub(record.AIAt) <= 2*aiTTL &&
			exitKnown && item.Clean && item.Class != ClassFlagged && item.Class != ClassUnknown &&
			AllProbesOK(record.AIProbes, q.AICheck)
		item.StrictBase = domain.On(q.Strict.Enabled) && listsLoaded && item.Residential && item.Clean && item.AIOK &&
			item.IPInfo.DNSBLComplete && !item.IPInfo.InDatacenterList && !item.IPInfo.InVPNList &&
			AllProbesOK(record.AIProbes, q.AICheck) && Stable(record, q.Strict.MinTests, q.Strict.MinSuccessRate)
		item.Strict = item.StrictBase && (!domain.On(q.RiskCheck.Enabled) || RiskPassed(item.IPInfo, q.RiskCheck, now))
		remark := linkinfo.Remark(item.Country, record.Protocol, item.Latency)
		if item.Residential {
			remark += " | 🏠"
		}
		if item.AIOK {
			remark += " | 🤖AI"
		}
		if item.Strict {
			remark += " | 💎"
		}
		renamed, err := linkinfo.Rename(record.Value, remark)
		if err != nil {
			renamed = record.Value
		}
		item.Value = renamed
		ranked = append(ranked, item)
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].Key < ranked[j].Key })
	return ranked
}

// sortBest orders by RankScore (Iran-reachable shape weighted over
// measured quality), the same order the curated outputs use.
func sortBest(items []Ranked) { sortRanked(items) }

func cleanTable(ranked []Ranked, zones []string) []CleanEntry {
	best := map[string]CleanEntry{}
	for _, item := range ranked {
		if !item.Clean {
			continue
		}
		entry, ok := best[item.reputationIP()]
		if !ok || item.Latency < entry.LatencyMs {
			best[item.reputationIP()] = CleanEntry{IP: item.reputationIP(), Country: item.Country, ISP: item.IPInfo.ISP, Hosting: item.IPInfo.Hosting, LatencyMs: item.Latency, DNSBL: zones}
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

// writeMargin is kept free before the run deadline for writing outputs and
// state after the network stages stop.
const writeMargin = 90 * time.Second

// NetBudget is the configured network budget, shortened so it ends
// writeMargin before deadline, but never below one minute.
func NetBudget(configured time.Duration, deadline time.Time, now time.Time) time.Duration {
	if deadline.IsZero() {
		return configured
	}
	left := deadline.Sub(now) - writeMargin
	if left < time.Minute {
		left = time.Minute
	}
	if left < configured {
		return left
	}
	return configured
}

// redactKey keeps an API key out of logs and reports. The key is also
// replaced in its URL-query-escaped form, because a *url.Error carries the
// full request URL and the key travels as a query parameter.
func redactKey(text, key string) string {
	if key == "" {
		return text
	}
	text = strings.ReplaceAll(text, key, "***")
	if escaped := url.QueryEscape(key); escaped != key {
		text = strings.ReplaceAll(text, escaped, "***")
	}
	return text
}
