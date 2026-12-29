package state

import (
	"encoding/json"
	"os"
	"path/filepath"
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

func TestHashSourceOriginsRewritesLegacyURLs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "candidates.json")
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	legacyURL := "https://raw.githubusercontent.com/someone/repo/main/sub.txt"
	legacy := CandidateData{Candidates: map[string]Candidate{
		"source:" + legacyURL: {
			ID: "source:" + legacyURL, Kind: domain.DiscoverySource, Value: legacyURL, Status: CandidatePending,
			FirstSeenAt: day, LastSeenAt: day,
			Origins: map[string]time.Time{
				"source:" + legacyURL: day,
				"telegram:chan":       day,
			},
		},
	}}
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}

	store, err := OpenCandidates(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := store.HashSourceOrigins(); n != 1 {
		t.Fatalf("HashSourceOrigins = %d, want 1", n)
	}
	if n := store.HashSourceOrigins(); n != 0 {
		t.Fatalf("second HashSourceOrigins = %d, want 0", n)
	}
	got := store.Data().Candidates["source:"+legacyURL]
	want := "source:" + domain.SourceID(legacyURL)
	if _, ok := got.Origins[want]; !ok {
		t.Fatalf("origin %q missing after hash: %v", want, got.Origins)
	}
	if _, ok := got.Origins["source:"+legacyURL]; ok {
		t.Fatal("raw URL origin label survived")
	}
	if !got.Origins["telegram:chan"].Equal(day) {
		t.Fatal("unrelated origin label changed")
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var onDisk CandidateData
	if err := json.Unmarshal(saved, &onDisk); err != nil {
		t.Fatal(err)
	}
	origins := onDisk.Candidates["source:"+legacyURL].Origins
	if _, ok := origins[want]; !ok {
		t.Fatalf("hashed origin label not saved: %v", origins)
	}
	for origin := range origins {
		if rest, ok := strings.CutPrefix(origin, "source:"); ok && strings.Contains(rest, "://") {
			t.Fatalf("candidates.json still holds a raw URL origin label: %q", origin)
		}
	}
}

func TestHashSourceOriginsKeepsLatestWhenLabelsCollide(t *testing.T) {
	path := filepath.Join(t.TempDir(), "candidates.json")
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	legacyURL := "https://example.com/feed.txt"
	hashed := "source:" + domain.SourceID(legacyURL)
	for _, tc := range []struct {
		name     string
		legacyAt time.Time
		hashedAt time.Time
		want     time.Time
	}{
		{"hashed newer", day, day.Add(48 * time.Hour), day.Add(48 * time.Hour)},
		{"legacy newer", day.Add(72 * time.Hour), day, day.Add(72 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy := CandidateData{Candidates: map[string]Candidate{
				"source:" + legacyURL: {
					ID: "source:" + legacyURL, Kind: domain.DiscoverySource, Value: legacyURL, Status: CandidatePending,
					FirstSeenAt: day, LastSeenAt: day,
					Origins: map[string]time.Time{
						"source:" + legacyURL: tc.legacyAt,
						hashed:                tc.hashedAt,
					},
				},
			}}
			raw, err := json.Marshal(legacy)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			store, err := OpenCandidates(path)
			if err != nil {
				t.Fatal(err)
			}
			if n := store.HashSourceOrigins(); n != 1 {
				t.Fatalf("HashSourceOrigins = %d, want 1", n)
			}
			origins := store.Data().Candidates["source:"+legacyURL].Origins
			if len(origins) != 1 || !origins[hashed].Equal(tc.want) {
				t.Fatalf("origins after merge = %v, want only %s at %s", origins, hashed, tc.want)
			}
		})
	}
}
