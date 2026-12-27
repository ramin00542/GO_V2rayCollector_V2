package mtproxy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// Tested is one proxy that answered the MTProto handshake.
type Tested struct {
	domain.MTProxy
	Link      string `json:"link"`
	LatencyMs int    `json:"latency_ms"`
}

// Stats summarizes one proxy test round for the quality report.
type Stats struct {
	Found   int
	Tested  int
	Working int
}

// CheckAll live-tests proxies with bounded concurrency. At most limit
// proxies are tested (the rest wait for a later run); only proxies that
// answer the handshake are returned, fastest first.
func CheckAll(ctx context.Context, proxies []domain.MTProxy, limit, concurrency int) ([]Tested, Stats) {
	stats := Stats{Found: len(proxies)}
	if limit > 0 && len(proxies) > limit {
		proxies = proxies[:limit]
	}
	if concurrency < 1 {
		concurrency = 16
	}
	stats.Tested = len(proxies)
	type outcome struct {
		proxy   domain.MTProxy
		latency time.Duration
		ok      bool
	}
	jobs := make(chan domain.MTProxy)
	results := make(chan outcome, len(proxies))
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				latency, err := Check(ctx, p)
				results <- outcome{p, latency, err == nil}
			}
		}()
	}
	go func() {
		for _, p := range proxies {
			jobs <- p
		}
		close(jobs)
	}()
	wg.Wait()
	close(results)
	var working []Tested
	for r := range results {
		if r.ok {
			working = append(working, Tested{MTProxy: r.proxy, Link: Link(r.proxy), LatencyMs: int(r.latency.Milliseconds())})
		}
	}
	sort.Slice(working, func(i, j int) bool {
		if working[i].LatencyMs != working[j].LatencyMs {
			return working[i].LatencyMs < working[j].LatencyMs
		}
		return working[i].Key() < working[j].Key()
	})
	stats.Working = len(working)
	return working, stats
}

// WriteOutput writes output/mtproto/proxies.txt (clickable t.me/proxy
// links, fastest first) and proxies.json (same list with latency and
// source). An empty working list still writes both files so stale
// proxies never linger.
func WriteOutput(dir string, working []Tested, now time.Time) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# Telegram MTProto proxies, live-tested " + now.UTC().Format(time.RFC3339) + "\n")
	b.WriteString("# Sorted by measured latency. A proxy carries Telegram traffic only.\n")
	for _, p := range working {
		b.WriteString(p.Link + "\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "proxies.txt"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	payload := struct {
		GeneratedAt string   `json:"generated_at"`
		Count       int      `json:"count"`
		Proxies     []Tested `json:"proxies"`
	}{now.UTC().Format(time.RFC3339), len(working), working}
	if payload.Proxies == nil {
		payload.Proxies = []Tested{}
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "proxies.json"), append(data, '\n'), 0o644)
}
