package quality

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// AI probe verdicts.
const (
	AIOK      = "ok"
	AIBlocked = "blocked"
	AIUnknown = "unknown"
)

// AIResult is the outcome of all AI probes through one tunnel.
type AIResult struct {
	Status string            // ok, blocked or unknown
	Probes map[string]string // probe name -> verdict
}

// EvaluateAIProbe sends one anonymous GET/HEAD and judges the answer. It
// never sends credentials or cookies; network errors and unexpected answers
// are "unknown".
func EvaluateAIProbe(ctx context.Context, client *http.Client, probe domain.AIProbe) string {
	method := strings.ToUpper(probe.Method)
	if method == "" {
		method = http.MethodGet
	}
	request, err := http.NewRequestWithContext(ctx, method, probe.URL, nil)
	if err != nil {
		return AIUnknown
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36")
	request.Header.Set("Accept-Language", "en-US,en;q=0.9")
	response, err := client.Do(request)
	if err != nil {
		return AIUnknown
	}
	defer response.Body.Close()
	if headerBlocked(probe.BlockedHeaders, response.Header) {
		return AIBlocked
	}
	body, _ := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	return judgeAI(probe, response.StatusCode, response.Header.Get("Location"), string(body))
}

// headerBlocked reports whether any configured header contains its value.
func headerBlocked(rules map[string]string, header http.Header) bool {
	for name, value := range rules {
		got := strings.ToLower(header.Get(name))
		if got != "" && strings.Contains(got, strings.ToLower(value)) {
			return true
		}
	}
	return false
}

// AllProbesOK reports whether every probe of a stored AI result said ok.
func AllProbesOK(probes map[string]string, settings domain.AICheckSettings) bool {
	if len(settings.Probes) == 0 {
		return false
	}
	for _, probe := range settings.Probes {
		if probes[probe.Name] != AIOK {
			return false
		}
	}
	return true
}

func judgeAI(probe domain.AIProbe, status int, location, body string) string {
	text := strings.ToLower(body + "\n" + location)
	for _, marker := range probe.BlockedContains {
		if marker != "" && strings.Contains(text, strings.ToLower(marker)) {
			return AIBlocked
		}
	}
	for _, code := range probe.BlockedStatus {
		if code == status {
			return AIBlocked
		}
	}
	if probe.CountryPattern != "" {
		if pattern, err := regexp.Compile(probe.CountryPattern); err == nil {
			if match := pattern.FindStringSubmatch(body); len(match) > 1 && match[1] != "" {
				for _, blocked := range probe.BlockedCountries {
					if strings.EqualFold(blocked, match[1]) {
						return AIBlocked
					}
				}
				return AIOK
			}
		}
		if len(probe.OKContains) == 0 && len(probe.OKStatus) == 0 {
			return AIUnknown
		}
	}
	if probe.TraceLoc {
		if status != http.StatusOK {
			return AIUnknown
		}
		loc := normalizeCountry(ParseTrace(body)["loc"])
		if loc == "" {
			return AIUnknown
		}
		for _, blocked := range probe.BlockedCountries {
			if strings.EqualFold(blocked, loc) {
				return AIBlocked
			}
		}
		return AIOK
	}
	statusOK := len(probe.OKStatus) == 0
	for _, code := range probe.OKStatus {
		if code == status {
			statusOK = true
		}
	}
	if !statusOK {
		return AIUnknown
	}
	if len(probe.OKContains) == 0 {
		if len(probe.OKStatus) == 0 && (status < 200 || status >= 400) {
			return AIUnknown
		}
		return AIOK
	}
	for _, marker := range probe.OKContains {
		if marker != "" && strings.Contains(text, strings.ToLower(marker)) {
			return AIOK
		}
	}
	return AIUnknown
}

// CheckAI runs every probe through the client. The config is ai_ok when no
// probe says blocked and at least minOK probes say ok.
func CheckAI(ctx context.Context, client *http.Client, probes []domain.AIProbe, minOK int, timeout time.Duration) AIResult {
	result := AIResult{Status: AIUnknown, Probes: map[string]string{}}
	ok, blocked := 0, 0
	for _, probe := range probes {
		if ctx.Err() != nil {
			result.Probes[probe.Name] = AIUnknown
			continue
		}
		probeCtx, cancel := context.WithTimeout(ctx, timeout)
		verdict := EvaluateAIProbe(probeCtx, client, probe)
		cancel()
		result.Probes[probe.Name] = verdict
		switch verdict {
		case AIOK:
			ok++
		case AIBlocked:
			blocked++
		}
	}
	switch {
	case blocked > 0:
		result.Status = AIBlocked
	case ok >= minOK && ok > 0:
		result.Status = AIOK
	}
	return result
}

// AIStats summarizes an AI-readiness pass.
type AIStats struct {
	Planned int
	Checked int
	OK      int
	Blocked int
	Unknown int
	Failed  int // the tunnel itself did not come up
	Skipped int
}

// selectForAI returns the keys to check this run: working, not flagged
// (per scope), exit IP known, result older than ttl. Residential first, then
// by score.
func selectForAI(store *Store, intel *IntelStore, now time.Time, maxAge time.Duration, settings domain.AICheckSettings, keywords []string) []string {
	ttl := time.Duration(settings.CacheTTLHours) * time.Hour
	type pick struct {
		key         string
		residential bool
		score       float64
	}
	var picks []pick
	for key, record := range store.Data.Records {
		if !record.Working(now, maxAge) || !Probeable(record.Protocol) {
			continue
		}
		if !record.AIAt.IsZero() && now.Sub(record.AIAt) < ttl {
			continue
		}
		class := ClassUnknown
		if record.ExitIP != "" {
			class = Classify(intel.Data.IPs[record.ExitIP], keywords...)
		}
		switch settings.Scope {
		case "clean_residential":
			if class != ClassResidential {
				continue
			}
		case "working":
		default: // clean
			if class == ClassFlagged || class == ClassUnknown {
				continue
			}
		}
		picks = append(picks, pick{key: key, residential: class == ClassResidential, score: record.Score(now)})
	}
	sort.Slice(picks, func(i, j int) bool {
		if picks[i].residential != picks[j].residential {
			return picks[i].residential
		}
		if picks[i].score != picks[j].score {
			return picks[i].score > picks[j].score
		}
		return picks[i].key < picks[j].key
	})
	if len(picks) > settings.MaxPerRun {
		picks = picks[:settings.MaxPerRun]
	}
	out := make([]string, 0, len(picks))
	for _, item := range picks {
		out = append(out, item.key)
	}
	return out
}

// RunAIChecks opens a tunnel for each selected config and runs the AI
// probes through it, bounded by concurrency and the time budget.
func RunAIChecks(ctx context.Context, store *Store, infos map[string]linkinfo.Info, keys []string, prober TunnelProber, settings domain.AICheckSettings, now time.Time) AIStats {
	stats := AIStats{Planned: len(keys)}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(settings.BudgetSeconds)*time.Second)
	defer cancel()
	timeout := time.Duration(settings.TimeoutSeconds) * time.Second
	jobs := make(chan string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	workers := settings.Concurrency
	if workers < 1 {
		workers = 1 // zero would deadlock dispatch until the budget ends
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for key := range jobs {
				mu.Lock()
				record := store.Data.Records[key]
				mu.Unlock()
				if record == nil {
					mu.Lock()
					stats.Skipped++
					mu.Unlock()
					continue
				}
				var result *AIResult
				func() {
					defer func() { _ = recover() }() // one bad tunnel must not kill the run
					prober.ProbeTunnel(ctx, record.Value, infos[key], func(ctx context.Context, client *http.Client) {
						checked := CheckAI(ctx, client, settings.Probes, settings.MinOK, timeout)
						result = &checked
					})
				}()
				mu.Lock()
				switch {
				case result == nil && ctx.Err() != nil:
					stats.Skipped++
				case result == nil:
					stats.Failed++
				default:
					record := store.Data.Records[key]
					if record == nil {
						stats.Skipped++
						break
					}
					record.AIStatus = result.Status
					record.AIProbes = result.Probes
					record.AIAt = now
					stats.Checked++
					switch result.Status {
					case AIOK:
						stats.OK++
					case AIBlocked:
						stats.Blocked++
					default:
						stats.Unknown++
					}
				}
				mu.Unlock()
			}
		}()
	}
	for index, key := range keys {
		select {
		case jobs <- key:
		case <-ctx.Done():
			mu.Lock()
			stats.Skipped += len(keys) - index
			mu.Unlock()
			goto done
		}
	}
done:
	close(jobs)
	wg.Wait()
	return stats
}

var _ TunnelProber = (*AutoProber)(nil)
