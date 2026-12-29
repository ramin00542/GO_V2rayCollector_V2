package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/parser"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/provider"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

func TestCandidateStatusNeedsRealConfigs(t *testing.T) {
	if got := candidateStatus(domain.ProviderResult{Accepted: 2}, 3); got != state.CandidateNoConfig {
		t.Fatalf("2 configs must not qualify a source needing 3: %s", got)
	}
	if got := candidateStatus(domain.ProviderResult{Accepted: 3}, 3); got != state.CandidateQualified {
		t.Fatalf("3 configs must qualify: %s", got)
	}
	if got := candidateStatus(domain.ProviderResult{Accepted: 1}, 0); got != state.CandidateQualified {
		t.Fatalf("min 0 means 1: %s", got)
	}
	if got := candidateStatus(domain.ProviderResult{Error: "x", HTTPStatus: 404}, 1); got != state.CandidateNotFound {
		t.Fatalf("404: %s", got)
	}
}

func TestObserverCapsNewCandidates(t *testing.T) {
	store, err := state.OpenCandidates(filepath.Join(t.TempDir(), "c.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	store.Observe(domain.DiscoveryChannel, "known_one", "seed", now)
	stats := &DiscoveryStats{}
	obs := &observer{store: store, now: now, limit: 2, stats: stats}
	obs.observe(domain.ProviderResult{Discovered: []domain.DiscoveredLink{
		{Kind: domain.DiscoveryChannel, Value: "new_one"},
		{Kind: domain.DiscoveryChannel, Value: "new_two"},
		{Kind: domain.DiscoveryChannel, Value: "new_three"},
		{Kind: domain.DiscoveryChannel, Value: "known_one"},
	}}, "telegram:x")
	if stats.NewCandidates != 2 || stats.SkippedByCap != 1 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if store.Known(domain.DiscoveryChannel, "new_three") {
		t.Fatal("capped candidate must not be queued")
	}
	if c := store.Data().Candidates["channel:known_one"]; len(c.Origins) != 2 {
		t.Fatalf("known candidates are still updated past the cap: %+v", c)
	}
}

// Links the parser skips as not configs (web pages, subscription-panel
// links with a token) must not reach the discovery queue either: the
// panel link is dropped by the observer, ordinary discovery is unchanged.
func TestSubscriptionTokenLinksNeverQueued(t *testing.T) {
	store, err := state.OpenCandidates(filepath.Join(t.TempDir(), "c.json"))
	if err != nil {
		t.Fatal(err)
	}
	const token = "FAKEtoken0123456789abcdefFAKE"
	body := strings.Join([]string{
		"https://panel.example.com:2096/sub/" + token,
		"https://example.com/page",
		"https://raw.githubusercontent.com/someone/repo/main/sub.txt",
	}, "\n")
	// The same body the parser sees: none of these links is a config.
	if configs, rejected := parser.Extract(body, false); len(configs) != 0 || len(rejected) != 0 {
		t.Fatalf("parser: configs=%d rejected=%d", len(configs), len(rejected))
	}
	discovered := provider.DiscoverPublicLinks(body)
	discovered = append(discovered, domain.DiscoveredLink{Kind: domain.DiscoverySource, Value: "https://panel.example.com:2096/sub/" + token})
	stats := &DiscoveryStats{}
	obs := &observer{store: store, now: time.Now(), limit: 10, stats: stats}
	obs.observe(domain.ProviderResult{Discovered: discovered}, "telegram:x")
	obs.add(domain.DiscoveredLink{Kind: domain.DiscoverySource, Value: "http://192.0.2.1:8080/sub/" + token}, "github-search")
	for _, candidate := range store.Data().Candidates {
		if strings.Contains(candidate.Value, token) || strings.Contains(candidate.Value, "example.com/page") {
			t.Fatalf("a parser-skipped link was queued (%s candidate)", candidate.Kind)
		}
	}
	if !store.Known(domain.DiscoverySource, "https://raw.githubusercontent.com/someone/repo/main/sub.txt") {
		t.Fatal("ordinary discovery must keep working")
	}
	if stats.NewCandidates != 1 {
		t.Fatalf("NewCandidates = %d, want 1", stats.NewCandidates)
	}
}
