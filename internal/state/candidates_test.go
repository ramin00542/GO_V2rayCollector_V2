package state

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestCandidatePromotionNeedsIndependentSuccesses(t *testing.T) {
	store, err := OpenCandidates(t.TempDir() + "/candidates.json")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC)
	store.Observe(domain.DiscoveryChannel, "example", "telegram:seed", now)
	candidate := store.Eligible(domain.DiscoveryChannel, now, 10, 14)[0]
	updated := store.Result(candidate.ID, CandidateQualified, now, 3, 6*time.Hour)
	if updated.Status == CandidatePromoted || updated.Successes != 1 {
		t.Fatalf("unexpected first result: %#v", updated)
	}
	updated = store.Result(candidate.ID, CandidateQualified, now.Add(time.Hour), 3, 6*time.Hour)
	if updated.Successes != 1 {
		t.Fatal("success within interval must not count twice")
	}
	updated = store.Result(candidate.ID, CandidateQualified, now.Add(7*time.Hour), 3, 6*time.Hour)
	updated = store.Result(candidate.ID, CandidateQualified, now.Add(14*time.Hour), 3, 6*time.Hour)
	if updated.Status != CandidatePromoted {
		t.Fatalf("candidate was not promoted: %#v", updated)
	}
}

func TestCandidateJSONOmitsZeroTimestamps(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	raw, err := json.Marshal(Candidate{ID: "channel:x", FirstSeenAt: now, LastSeenAt: now})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"last_checked_at"`, `"last_success_at"`, "0001-01-01"} {
		if strings.Contains(string(raw), field) {
			t.Errorf("unset %s must be omitted: %s", field, raw)
		}
	}
	raw, err = json.Marshal(Candidate{ID: "channel:x", LastCheckedAt: now, LastSuccessAt: now})
	if err != nil {
		t.Fatal(err)
	}
	var decoded Candidate
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.LastCheckedAt.Equal(now) || !decoded.LastSuccessAt.Equal(now) {
		t.Fatalf("round trip lost timestamps: %+v", decoded)
	}
}
