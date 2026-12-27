package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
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
