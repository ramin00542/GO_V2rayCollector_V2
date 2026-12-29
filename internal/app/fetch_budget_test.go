package app

import (
	"context"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestFetchContextEndsBeforeQualityReserve(t *testing.T) {
	now := time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)
	deadline := now.Add(18 * time.Minute)
	ctx, cancel := fetchContext(context.Background(), deadline, now)
	defer cancel()
	end, ok := ctx.Deadline()
	if !ok || !end.Equal(deadline.Add(-qualityReserve)) {
		t.Fatalf("fetch deadline = %v, want %v", end, deadline.Add(-qualityReserve))
	}
	// No run deadline: the parent context passes through.
	ctx, cancel = fetchContext(context.Background(), time.Time{}, now)
	defer cancel()
	if _, ok := ctx.Deadline(); ok {
		t.Fatal("no deadline should mean no fetch deadline")
	}
	// A deadline already inside the reserve still allows one minute.
	ctx, cancel = fetchContext(context.Background(), now.Add(time.Minute), now)
	defer cancel()
	end, _ = ctx.Deadline()
	if !end.Equal(now.Add(time.Minute)) {
		t.Fatalf("minimum fetch window: %v", end)
	}
}

func TestPhaseBudget(t *testing.T) {
	now := time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)
	if got := phaseBudget(time.Time{}, now, maxMTProtoBudget); got != maxMTProtoBudget {
		t.Fatalf("no deadline: %v", got)
	}
	if got := phaseBudget(now.Add(20*time.Minute), now, maxMTProtoBudget); got != maxMTProtoBudget {
		t.Fatalf("plenty of time: %v", got)
	}
	if got := phaseBudget(now.Add(qualityReserve+time.Minute), now, maxMTProtoBudget); got != time.Minute {
		t.Fatalf("tight: %v", got)
	}
	if got := phaseBudget(now.Add(qualityReserve), now, maxMTProtoBudget); got != 0 {
		t.Fatalf("no time left must skip: %v", got)
	}
}

func TestFetchSkippedOnlyForBudgetCuts(t *testing.T) {
	parent := context.Background()
	fetchCtx, cancel := context.WithCancel(parent)
	item := domain.ProviderResult{Error: "context deadline exceeded"}
	if fetchSkipped(parent, fetchCtx, item) {
		t.Fatal("live fetch context is not a skip")
	}
	cancel()
	if !fetchSkipped(parent, fetchCtx, item) {
		t.Fatal("budget-cut fetch must be a skip, not a health failure")
	}
	if fetchSkipped(parent, fetchCtx, domain.ProviderResult{}) {
		t.Fatal("successful fetch is not a skip")
	}
	deadParent, cancelParent := context.WithCancel(parent)
	cancelParent()
	if fetchSkipped(deadParent, fetchCtx, item) {
		t.Fatal("parent cancellation is a real stop, not a budget skip")
	}
}

func TestRotateByRunChangesStartAndKeepsAll(t *testing.T) {
	items := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	first := rotateByRun(items, time.Unix(1200*1000, 0))
	second := rotateByRun(items, time.Unix(1200*1001, 0))
	if len(first) != len(items) || len(second) != len(items) {
		t.Fatalf("rotation lost items: %v %v", first, second)
	}
	seen := map[int]bool{}
	for _, item := range first {
		seen[item] = true
	}
	if len(seen) != len(items) {
		t.Fatalf("rotation duplicated items: %v", first)
	}
	if first[0] == second[0] {
		t.Fatalf("consecutive runs must start at different sources: %v %v", first, second)
	}
	if got := rotateByRun([]int{1}, time.Now()); len(got) != 1 {
		t.Fatalf("single item: %v", got)
	}
}

func TestPublicFetchConfigRetriesOnce(t *testing.T) {
	cfg := publicFetchConfig()
	if cfg.Retries != 1 || !cfg.PublicOnly {
		t.Fatalf("fetch config = %+v, want one retry and public-only", cfg)
	}
}
