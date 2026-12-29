package app

import (
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestRunDeadline(t *testing.T) {
	start := time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)
	env := func(v string) func(string) string { return func(string) string { return v } }
	if got := RunDeadline(start, env("")); !got.IsZero() {
		t.Fatalf("unset: %v", got)
	}
	if got := RunDeadline(start, env("abc")); !got.IsZero() {
		t.Fatalf("invalid: %v", got)
	}
	if got := RunDeadline(start, env("1080")); !got.Equal(start.Add(18 * time.Minute)) {
		t.Fatalf("1080: %v", got)
	}
}

func TestDiscoveryBudget(t *testing.T) {
	now := time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)
	var s domain.CollectorSettings
	s.Quality.TotalBudgetSeconds = 600
	if got := discoveryBudget(time.Time{}, s, now); got != maxDiscoveryBudget {
		t.Fatalf("no deadline: %v", got)
	}
	// 10 min quality + 3 min reserve = 13 min; 20 min left -> capped.
	if got := discoveryBudget(now.Add(20*time.Minute), s, now); got != maxDiscoveryBudget {
		t.Fatalf("plenty: %v", got)
	}
	if got := discoveryBudget(now.Add(14*time.Minute), s, now); got != time.Minute {
		t.Fatalf("tight: %v", got)
	}
	if got := discoveryBudget(now.Add(13*time.Minute), s, now); got != 0 {
		t.Fatalf("none: %v", got)
	}
}
