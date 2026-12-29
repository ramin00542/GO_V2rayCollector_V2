package quality

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/proxy"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/repository"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/singbox"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/xray"
)

// Candidate is one de-duplicated config collected recently.
type Candidate struct {
	Key      string
	Value    string
	Info     linkinfo.Info
	Channels []string
	LastSeen time.Time
}

// tracked lists the protocols the pipeline tracks. Hysteria2 and TUIC are
// probed through sing-box when it is installed.
var tracked = map[domain.Protocol]bool{
	domain.ProtocolVLESS: true, domain.ProtocolVMess: true, domain.ProtocolTrojan: true,
	domain.ProtocolShadowsocks: true, domain.ProtocolHysteria2: true, domain.ProtocolTUIC: true,
}

// Dedup builds candidates from state entries seen since `since`, collapsing
// links that point to the same server and credential regardless of remark.
func Dedup(entries map[string]state.Entry, since time.Time) []Candidate {
	byKey := map[string]*Candidate{}
	channels := map[string]map[string]bool{}
	for _, entry := range entries {
		if !tracked[entry.Protocol] || entry.LastSeenAt.Before(since) {
			continue
		}
		info, err := linkinfo.Parse(entry.Value)
		if err != nil {
			continue
		}
		key := info.IdentityKey()
		current, exists := byKey[key]
		if !exists || entry.LastSeenAt.After(current.LastSeen) || (entry.LastSeenAt.Equal(current.LastSeen) && entry.Value < current.Value) {
			byKey[key] = &Candidate{Key: key, Value: entry.Value, Info: info, LastSeen: entry.LastSeenAt}
		}
		if channels[key] == nil {
			channels[key] = map[string]bool{}
		}
		for _, observation := range entry.Observations {
			if observation.Kind != domain.SourceTelegram {
				continue
			}
			if name := repository.NormalizeTelegramChannel(observation.Channel); name != "" {
				channels[key][name] = true
			}
		}
	}
	out := make([]Candidate, 0, len(byKey))
	for key, candidate := range byKey {
		for name := range channels[key] {
			candidate.Channels = append(candidate.Channels, name)
		}
		sort.Strings(candidate.Channels)
		out = append(out, *candidate)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Probeable reports whether a protocol can be connectivity tested.
func Probeable(protocol domain.Protocol) bool {
	switch protocol {
	case domain.ProtocolVLESS, domain.ProtocolVMess, domain.ProtocolTrojan, domain.ProtocolShadowsocks:
		return true
	}
	return false
}

// Outcome is what a prober returns for one link.
type Outcome struct {
	OK          bool
	Latency     time.Duration
	Err         string
	Unsupported string
	Engine      string
}

// Prober tests one link.
type Prober interface {
	Probe(ctx context.Context, value string, info linkinfo.Info) Outcome
}

// XrayProbeFunc matches (*xray.Runner).ProbeTunnel; it is a field so tests
// can replace it.
type XrayProbeFunc func(ctx context.Context, info linkinfo.Info, fn xray.TunnelFunc) (time.Duration, error)

// TunnelProber is a Prober that can run extra requests through the tunnel
// of a config that passed its test (fn is only called on success).
type TunnelProber interface {
	Prober
	ProbeTunnel(ctx context.Context, value string, info linkinfo.Info, fn xray.TunnelFunc) Outcome
}

// AutoProber prefers Xray and falls back to the built-in Go dialers for
// links Xray cannot run (or when Xray is not installed). Hysteria2 and TUIC
// (QUIC) go to sing-box when it is installed.
type AutoProber struct {
	Xray      XrayProbeFunc // nil when xray is unavailable or disabled
	SingBox   XrayProbeFunc // nil when sing-box is unavailable
	Native    bool
	ProbeURLs []string
	Timeout   time.Duration
}

// QUICProtocols are tested only through sing-box.
func isQUIC(protocol domain.Protocol) bool { return singbox.Supported(protocol) }

// Testable reports whether this prober can test the protocol at all, so
// the selection never spends slots on links that would only be skipped.
func (p *AutoProber) Testable(protocol domain.Protocol) bool {
	if isQUIC(protocol) {
		return p.SingBox != nil
	}
	return Probeable(protocol)
}

// NewProber builds the prober for the configured mode.
func NewProber(settings domain.TesterSettings, workDir string) (prober *AutoProber, description string) {
	timeout := time.Duration(settings.TimeoutSeconds) * time.Second
	prober = &AutoProber{ProbeURLs: settings.ProbeURLs, Timeout: timeout, Native: settings.Mode != "xray"}
	description = "native"
	if binary := singbox.FindBinary(settings.SingBoxPath); binary != "" && settings.Mode != "native" {
		runner := &singbox.Runner{Binary: binary, ProbeURLs: settings.ProbeURLs, Timeout: timeout, WorkDir: workDir}
		prober.SingBox = runner.ProbeTunnel
		defer func() { description += " + sing-box for hysteria2/tuic" }()
	}
	if settings.Mode != "native" {
		if binary := xray.FindBinary(settings.XrayPath); binary != "" {
			runner := &xray.Runner{Binary: binary, ProbeURLs: settings.ProbeURLs, Timeout: timeout, WorkDir: workDir}
			prober.Xray = runner.ProbeTunnel
			description = "xray (" + binary + ")"
			if prober.Native {
				description += " + native fallback"
			}
		} else if settings.Mode == "xray" {
			description = "none (xray not found)"
		} else {
			description = "native (xray not found)"
		}
	}
	return prober, description
}

// Probe implements Prober.
func (p *AutoProber) Probe(ctx context.Context, value string, info linkinfo.Info) Outcome {
	return p.ProbeTunnel(ctx, value, info, nil)
}

// ProbeTunnel implements TunnelProber.
func (p *AutoProber) ProbeTunnel(ctx context.Context, value string, info linkinfo.Info, fn xray.TunnelFunc) Outcome {
	if isQUIC(info.Protocol) {
		if p.SingBox == nil {
			return Outcome{Unsupported: "sing-box not available for " + string(info.Protocol)}
		}
		latency, err := p.SingBox(ctx, info, fn)
		if err == nil {
			return Outcome{OK: true, Latency: latency, Engine: "sing-box"}
		}
		var unsupported *xray.UnsupportedError
		if errors.As(err, &unsupported) {
			return Outcome{Unsupported: unsupported.Error()}
		}
		return Outcome{Err: err.Error(), Engine: "sing-box"}
	}
	reason := ""
	if p.Xray != nil {
		latency, err := p.Xray(ctx, info, fn)
		if err == nil {
			return Outcome{OK: true, Latency: latency, Engine: "xray"}
		}
		var unsupported *xray.UnsupportedError
		if !errors.As(err, &unsupported) {
			return Outcome{Err: err.Error(), Engine: "xray"}
		}
		reason = unsupported.Error()
	}
	if !p.Native {
		if reason == "" {
			reason = "xray not available"
		}
		return Outcome{Unsupported: reason}
	}
	dialer, err := proxy.NewDialer(value)
	if err != nil {
		if proxy.ErrUnsupported(err) {
			return Outcome{Unsupported: err.Error()}
		}
		return Outcome{Err: err.Error(), Engine: "native"}
	}
	transport := &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, TLSHandshakeTimeout: p.Timeout}
	defer transport.CloseIdleConnections()
	latency, err := xray.HTTPProbe(ctx, transport, p.ProbeURLs, p.Timeout)
	if err != nil {
		return Outcome{Err: err.Error(), Engine: "native"}
	}
	if fn != nil {
		fn(ctx, xray.TunnelClient(transport, p.Timeout))
	}
	return Outcome{OK: true, Latency: latency, Engine: "native"}
}

// SelectForTesting orders records for this run: half of the slots go to
// configs that worked last time (oldest test first, to keep the best lists
// fresh), then never-tested configs, then failing ones. Removed configs
// are only retested after the cool-down. Never-tested configs are
// ordered by Iran-reachable shape and source-channel quality inside
// each protocol (see freshPriority), and farm duplicates are deferred
// (see deferFarms), so the bulk aggregator pool cannot crowd out the
// scarce Reality/CDN configs the curated lists need.
func SelectForTesting(store *Store, keys []string, now time.Time, settings domain.QualitySettings) []string {
	return SelectForTestingWith(store, keys, now, settings, Probeable)
}

// SelectForTestingWith is SelectForTesting with the prober's own view of
// which protocols it can test (Hysteria2/TUIC need sing-box).
func SelectForTestingWith(store *Store, keys []string, now time.Time, settings domain.QualitySettings, testable func(domain.Protocol) bool) []string {
	limit := settings.Tester.MaxTestsPerRun
	cooldown := time.Duration(settings.History.RetestRemovedHours) * time.Hour
	var good, fresh, failing []string
	for _, key := range keys {
		record := store.Data.Records[key]
		if record == nil || !testable(record.Protocol) {
			continue
		}
		if record.Unsupported != "" && now.Sub(record.UnsupportedAt) < 24*time.Hour {
			continue
		}
		last, tested := record.Last()
		switch {
		case !record.RemovedAt.IsZero():
			if now.Sub(record.RemovedAt) >= cooldown && now.Sub(time.Unix(last.At, 0)) >= cooldown {
				failing = append(failing, key)
			}
		case !tested:
			fresh = append(fresh, key)
		case last.OK:
			good = append(good, key)
		default:
			failing = append(failing, key)
		}
	}
	lastTested := func(key string) int64 {
		last, _ := store.Data.Records[key].Last()
		return last.At
	}
	byOldest := func(list []string) {
		sort.SliceStable(list, func(i, j int) bool {
			a, b := lastTested(list[i]), lastTested(list[j])
			if a != b {
				return a < b
			}
			return list[i] < list[j]
		})
	}
	byOldest(good)
	byOldest(failing)
	fresh = interleaveByProtocol(store, fresh, now)
	// Scarce protocols (under a tenth of the eligible pool: trojan,
	// hysteria2 and tuic in practice) go first in every bucket, so a
	// capped run never starves the protocols the best lists are short
	// of. Their whole pool is small, so this costs the common
	// protocols only a few slots.
	scarce := scarceProtocols(store, good, fresh, failing)
	goodScarce, goodCommon := splitScarce(store, good, scarce)
	freshScarce, freshCommon := splitScarce(store, fresh, scarce)
	failingScarce, failingCommon := splitScarce(store, failing, scarce)
	half := limit / 2
	if half > len(goodCommon) {
		half = len(goodCommon)
	}
	order := append([]string{}, goodScarce...)
	order = append(order, freshScarce...)
	order = append(order, goodCommon[:half]...)
	order = append(order, freshCommon...)
	order = append(order, failingScarce...)
	order = append(order, failingCommon...)
	order = append(order, goodCommon[half:]...)
	order = deferFarms(store, order, limit)
	if len(order) > limit {
		order = order[:limit]
	}
	return order
}

// deferFarms moves farm duplicates (same /24, port+provider or shared
// credential over a tight cap) behind every other candidate, so one
// operator's hundreds of near-identical endpoints cannot consume the
// run's test budget; deferred entries still backfill if slots remain.
func deferFarms(store *Store, order []string, limit int) []string {
	if limit <= 0 || len(order) <= 1 {
		return order
	}
	// Caps are ~1% of the run: tracker size limit/3 with the 3% caps.
	tracker := newDiversityTracker(max(limit/3, 20))
	kept := make([]string, 0, len(order))
	deferred := make([]string, 0)
	for _, key := range order {
		item := rankedOfRecord(store.Data.Records[key])
		if tracker.canTake(item, 0) {
			tracker.take(item)
			kept = append(kept, key)
		} else {
			deferred = append(deferred, key)
		}
	}
	return append(kept, deferred...)
}

// rankedOfRecord exposes a record's parsed shape for the farm keys;
// unparseable values simply have no keys and are never deferred.
func rankedOfRecord(record *Record) Ranked {
	if record == nil {
		return Ranked{}
	}
	item := Ranked{IP: record.IP, Protocol: record.Protocol}
	if info, err := linkinfo.Parse(record.Value); err == nil {
		item.Info = info
	}
	return item
}

// channelQuality is each Telegram channel's smoothed working ratio
// over the records attributed to it: (working+2)/(tested+4), so a
// channel with two lucky configs does not outrank a proven one.
func channelQuality(store *Store) map[string]float64 {
	tested := map[string]int{}
	working := map[string]int{}
	for _, record := range store.Data.Records {
		if record == nil || len(record.Channels) == 0 {
			continue
		}
		last, ok := record.Last()
		if !ok {
			continue
		}
		for _, channel := range record.Channels {
			tested[channel]++
			if last.OK && record.RemovedAt.IsZero() {
				working[channel]++
			}
		}
	}
	quality := make(map[string]float64, len(tested))
	for channel, n := range tested {
		quality[channel] = (float64(working[channel]) + 2) / (float64(n) + 4)
	}
	return quality
}

// freshPriority orders never-tested configs: Iran-reachable shape
// (65%) first, then the best source channel's proven quality (25%),
// then recency (10%). Newest-first alone let bulk aggregator dumps of
// bare Shadowsocks/VMess consume every fresh slot while Reality and
// CDN configs from quality channels waited untested.
func freshPriority(store *Store, quality map[string]float64, key string, now time.Time) float64 {
	record := store.Data.Records[key]
	shape := 0.0
	if info, err := linkinfo.Parse(record.Value); err == nil {
		shape = float64(IranScore(info)) / 100
	}
	channel := 0.5 // unknown source: neutral
	for _, name := range record.Channels {
		if q, ok := quality[name]; ok && q > channel {
			channel = q
		}
	}
	recency := clamp(1-now.Sub(record.LastSeen).Hours()/24, 0, 1)
	return 0.65*shape + 0.25*channel + 0.10*recency
}

// scarceProtocols marks protocols making up under a tenth of the
// eligible pool across all buckets.
func scarceProtocols(store *Store, buckets ...[]string) map[domain.Protocol]bool {
	counts := map[domain.Protocol]int{}
	total := 0
	for _, bucket := range buckets {
		for _, key := range bucket {
			counts[store.Data.Records[key].Protocol]++
			total++
		}
	}
	scarce := map[domain.Protocol]bool{}
	for protocol, count := range counts {
		if total > 0 && count*10 < total {
			scarce[protocol] = true
		}
	}
	return scarce
}

func splitScarce(store *Store, keys []string, scarce map[domain.Protocol]bool) (rare, common []string) {
	for _, key := range keys {
		if scarce[store.Data.Records[key].Protocol] {
			rare = append(rare, key)
		} else {
			common = append(common, key)
		}
	}
	return rare, common
}

// interleaveByProtocol orders never-tested configs by freshPriority
// within each protocol and then takes them round-robin across
// protocols, so a capped run covers every protocol instead of the
// alphabetically first one.
func interleaveByProtocol(store *Store, keys []string, now time.Time) []string {
	groups := map[domain.Protocol][]string{}
	for _, key := range keys {
		protocol := store.Data.Records[key].Protocol
		groups[protocol] = append(groups[protocol], key)
	}
	quality := channelQuality(store)
	priority := make(map[string]float64, len(keys))
	for _, key := range keys {
		priority[key] = freshPriority(store, quality, key, now)
	}
	protocols := make([]string, 0, len(groups))
	for protocol, list := range groups {
		protocols = append(protocols, string(protocol))
		sort.SliceStable(list, func(i, j int) bool {
			if priority[list[i]] != priority[list[j]] {
				return priority[list[i]] > priority[list[j]]
			}
			a, b := store.Data.Records[list[i]].LastSeen, store.Data.Records[list[j]].LastSeen
			if !a.Equal(b) {
				return a.After(b)
			}
			return list[i] < list[j]
		})
	}
	sort.Strings(protocols)
	out := make([]string, 0, len(keys))
	for index := 0; len(out) < len(keys); index++ {
		for _, protocol := range protocols {
			if list := groups[domain.Protocol(protocol)]; index < len(list) {
				out = append(out, list[index])
			}
		}
	}
	return out
}

// TestStats summarizes a test run.
type TestStats struct {
	Engine      string
	Planned     int
	Tested      int
	Working     int
	Unsupported int
	Skipped     int // not reached before the time budget ran out
	Duration    time.Duration
	ExitChecked int // exit IP lookups attempted through working tunnels
	ExitFound   int
}

// ExitPlan enables exit IP detection during the tests: up to Budget configs
// whose exit IP is older than TTL get one extra request through their tunnel.
type ExitPlan struct {
	Detector *ExitDetector
	Budget   int
	TTL      time.Duration
}

// RunTests probes the selected records with bounded concurrency and an overall
// time budget. Results are written back to the store.
func RunTests(ctx context.Context, store *Store, infos map[string]linkinfo.Info, order []string, prober Prober, settings domain.QualitySettings, now func() time.Time) TestStats {
	return RunTestsWithExit(ctx, store, infos, order, prober, settings, now, nil)
}

// RunTestsWithExit is RunTests that also records exit IPs per the plan.
func RunTestsWithExit(ctx context.Context, store *Store, infos map[string]linkinfo.Info, order []string, prober Prober, settings domain.QualitySettings, now func() time.Time, exit *ExitPlan) TestStats {
	stats := TestStats{Planned: len(order)}
	tunnel, _ := prober.(TunnelProber)
	// Reserve the exit-IP budget up front for the configs that need it
	// most: working configs with no known exit IP first, then the
	// stalest known ones. Spending it in test order wasted lookups on
	// fresh records while unknown ones stayed unknown run after run.
	var exitWanted map[string]bool
	if exit != nil && exit.Detector != nil && tunnel != nil {
		exitWanted = exitPriority(store, order, exit.Budget, exit.TTL, now())
	}
	started := time.Now()
	budget := time.Duration(settings.Tester.BudgetSeconds) * time.Second
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	type job struct {
		key   string
		value string
		info  linkinfo.Info
	}
	jobs := make(chan job)
	var mu sync.Mutex
	var wg sync.WaitGroup
	workers := settings.Tester.Concurrency
	if workers < 1 {
		// A zero here used to deadlock dispatch until the whole test
		// budget expired with nothing tested.
		workers = 1
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				wantExit := exitWanted[item.key]
				var outcome Outcome
				var found *ExitInfo
				exitTried := false
				// One malformed config must not panic the whole run:
				// the probe path parses untrusted links and drives
				// external binaries.
				func() {
					defer func() {
						if recovered := recover(); recovered != nil {
							outcome = Outcome{Err: fmt.Sprintf("probe panic: %v", recovered)}
						}
					}()
					if wantExit {
						outcome = tunnel.ProbeTunnel(ctx, item.value, item.info, func(ctx context.Context, client *http.Client) {
							exitTried = true
							if info, err := exit.Detector.Detect(ctx, client); err == nil {
								found = &info
							}
						})
					} else {
						outcome = prober.Probe(ctx, item.value, item.info)
					}
				}()
				if ctx.Err() != nil && !outcome.OK {
					// The budget expired mid-test: do not count it as a failure.
					mu.Lock()
					stats.Skipped++
					mu.Unlock()
					continue
				}
				mu.Lock()
				record := store.Data.Records[item.key]
				if record == nil {
					stats.Skipped++
					mu.Unlock()
					continue
				}
				if outcome.Unsupported != "" {
					record.Unsupported = truncate(outcome.Unsupported, 120)
					record.UnsupportedAt = now()
					stats.Unsupported++
				} else {
					record.Unsupported = ""
					record.UnsupportedAt = time.Time{}
					record.Engine = outcome.Engine
					millis := int(outcome.Latency / time.Millisecond)
					record.AddResult(Result{At: now().Unix(), OK: outcome.OK, Millis: millis}, settings.History.Size, settings.History.RemoveAfterFailures)
					stats.Tested++
					if outcome.OK {
						stats.Working++
					}
					if exitTried {
						stats.ExitChecked++
					}
					if outcome.OK && found != nil {
						record.ExitIP = found.IP
						record.ExitLoc = found.Loc
						record.ExitAt = now()
						stats.ExitFound++
					}
				}
				mu.Unlock()
			}
		}()
	}
	for index, key := range order {
		record := store.Data.Records[key]
		if record == nil {
			mu.Lock()
			stats.Skipped++
			mu.Unlock()
			continue
		}
		select {
		case jobs <- job{key: key, value: record.Value, info: infos[key]}:
		case <-ctx.Done():
			mu.Lock()
			stats.Skipped += len(order) - index
			mu.Unlock()
			goto done
		}
	}
done:
	close(jobs)
	wg.Wait()
	stats.Duration = time.Since(started)
	return stats
}

func truncate(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	// Step back to a rune boundary so the saved text stays valid UTF-8.
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	return value[:limit]
}

// exitPriority picks which of the ordered records get an exit-IP lookup
// this run: unknown exit IP first (oldest test first), then known exit
// IPs older than the TTL, stalest first. At most budget records.
func exitPriority(store *Store, order []string, budget int, ttl time.Duration, now time.Time) map[string]bool {
	if budget <= 0 {
		return nil
	}
	var unknown, stale []string
	for _, key := range order {
		record := store.Data.Records[key]
		if record == nil {
			continue
		}
		switch {
		case record.ExitIP == "" || record.ExitAt.IsZero():
			unknown = append(unknown, key)
		case now.Sub(record.ExitAt) >= ttl:
			stale = append(stale, key)
		}
	}
	byExitAt := func(list []string) {
		sort.SliceStable(list, func(i, j int) bool {
			a, b := store.Data.Records[list[i]].ExitAt, store.Data.Records[list[j]].ExitAt
			if !a.Equal(b) {
				return a.Before(b)
			}
			return list[i] < list[j]
		})
	}
	byExitAt(unknown)
	byExitAt(stale)
	wanted := make(map[string]bool, budget)
	for _, key := range append(unknown, stale...) {
		if len(wanted) >= budget {
			break
		}
		wanted[key] = true
	}
	return wanted
}
