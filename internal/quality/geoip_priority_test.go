package quality

import (
	"testing"
	"time"
)

// The exit-IP budget must go to configs with no known exit IP first, then
// to the stalest known ones; fresh records get nothing.
func TestExitPriorityUnknownFirst(t *testing.T) {
	now := time.Date(2026, 12, 27, 21, 0, 0, 0, time.UTC)
	store := &Store{Data: Data{Records: map[string]*Record{
		"fresh":   {ExitIP: "1.1.1.1", ExitAt: now.Add(-time.Hour)},
		"stale":   {ExitIP: "2.2.2.2", ExitAt: now.Add(-48 * time.Hour)},
		"unknown": {},
		"older":   {ExitIP: "3.3.3.3", ExitAt: now.Add(-96 * time.Hour)},
	}}}
	order := []string{"fresh", "stale", "unknown", "older"}

	wanted := exitPriority(store, order, 2, 12*time.Hour, now)
	if !wanted["unknown"] || !wanted["older"] || len(wanted) != 2 {
		t.Fatalf("want unknown+older, got %v", wanted)
	}
	wanted = exitPriority(store, order, 10, 12*time.Hour, now)
	if wanted["fresh"] || len(wanted) != 3 {
		t.Fatalf("fresh record must not consume budget, got %v", wanted)
	}
	if got := exitPriority(store, order, 0, 12*time.Hour, now); got != nil {
		t.Fatalf("zero budget must select nothing, got %v", got)
	}
}
