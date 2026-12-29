package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

type CandidateStatus string

const (
	CandidatePending   CandidateStatus = "pending"
	CandidateQualified CandidateStatus = "qualified"
	CandidatePromoted  CandidateStatus = "promoted"
	CandidateNoConfig  CandidateStatus = "no_config"
	CandidateNotFound  CandidateStatus = "not_found"
	CandidateUnknown   CandidateStatus = "unknown_error"
	CandidateExpired   CandidateStatus = "expired"
)

type Candidate struct {
	ID            string               `json:"id"`
	Kind          domain.DiscoveryKind `json:"kind"`
	Value         string               `json:"value"`
	Status        CandidateStatus      `json:"status"`
	FirstSeenAt   time.Time            `json:"first_seen_at"`
	LastSeenAt    time.Time            `json:"last_seen_at"`
	LastCheckedAt time.Time            `json:"last_checked_at,omitempty"`
	LastSuccessAt time.Time            `json:"last_success_at,omitempty"`
	Successes     int                  `json:"successes"`
	// RareYield counts scarce-protocol configs (trojan, hysteria2,
	// tuic) this candidate has yielded; it lifts the candidate in
	// the validation queue so rare-protocol sources are promoted
	// sooner. Quality criteria are unchanged.
	RareYield     int                  `json:"rare_yield,omitempty"`
	NoConfigCount int                  `json:"no_config_count"`
	NotFoundCount int                  `json:"not_found_count"`
	Origins       map[string]time.Time `json:"origins"`
}

// MarshalJSON writes the optional timestamps only when they are set.
// time.Time does not honour omitempty, so a plain struct wrote
// "0001-01-01T00:00:00Z" for every unset field; most candidates were never
// checked or never succeeded, so the two stamps were mostly zero. Older
// files that still carry the zero values decode unchanged.
func (c Candidate) MarshalJSON() ([]byte, error) {
	type candidateAlias Candidate
	type wire struct {
		candidateAlias
		LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
		LastSuccessAt *time.Time `json:"last_success_at,omitempty"`
	}
	w := wire{candidateAlias: candidateAlias(c)}
	set := func(t time.Time) *time.Time {
		if t.IsZero() {
			return nil
		}
		return &t
	}
	w.LastCheckedAt = set(c.LastCheckedAt)
	w.LastSuccessAt = set(c.LastSuccessAt)
	return json.Marshal(w)
}

type CandidateData struct {
	Candidates map[string]Candidate `json:"candidates"`
}

// CandidateStore is safe for concurrent use.
type CandidateStore struct {
	mu   sync.Mutex
	path string
	data CandidateData
}

func OpenCandidates(path string) (*CandidateStore, error) {
	s := &CandidateStore{path: path, data: CandidateData{Candidates: map[string]Candidate{}}}
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(b, &s.data); e != nil {
		return nil, e
	}
	if s.data.Candidates == nil {
		s.data.Candidates = map[string]Candidate{}
	}
	return s, nil
}

// Observe records a sighting and reports whether the candidate is new.
func (s *CandidateStore) Observe(kind domain.DiscoveryKind, value, origin string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := string(kind) + ":" + strings.ToLower(value)
	c, ok := s.data.Candidates[id]
	if !ok {
		c = Candidate{ID: id, Kind: kind, Value: value, Status: CandidatePending, FirstSeenAt: now, Origins: map[string]time.Time{}}
	}
	// Day granularity, as in the config store: sighting timestamps must
	// not rewrite the whole state file on every run.
	now = now.UTC().Truncate(24 * time.Hour)
	c.LastSeenAt = now
	if c.Origins == nil {
		c.Origins = map[string]time.Time{}
	}
	c.Origins[origin] = now
	s.data.Candidates[id] = c
	return !ok
}

// Known reports whether a candidate is already queued (in any status).
func (s *CandidateStore) Known(kind domain.DiscoveryKind, value string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data.Candidates[string(kind)+":"+strings.ToLower(value)]
	return ok
}
func (s *CandidateStore) Eligible(kind domain.DiscoveryKind, now time.Time, budget int, expiryDays int) []Candidate {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Candidate
	for _, c := range s.data.Candidates {
		if c.Kind != kind || c.Status == CandidatePromoted || c.Status == CandidateExpired {
			continue
		}
		if now.Sub(c.FirstSeenAt) > time.Duration(expiryDays)*24*time.Hour {
			c.Status = CandidateExpired
			s.data.Candidates[c.ID] = c
			continue
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return score(out[i]) > score(out[j]) })
	if len(out) > budget {
		out = out[:budget]
	}
	return out
}

// EligibleAll returns all eligible candidates without budget limit
// This is useful for processing all candidates in batches
func (s *CandidateStore) EligibleAll(kind domain.DiscoveryKind, now time.Time, expiryDays int) []Candidate {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Candidate
	for _, c := range s.data.Candidates {
		if c.Kind != kind || c.Status == CandidatePromoted || c.Status == CandidateExpired {
			continue
		}
		if now.Sub(c.FirstSeenAt) > time.Duration(expiryDays)*24*time.Hour {
			c.Status = CandidateExpired
			s.data.Candidates[c.ID] = c
			continue
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return score(out[i]) > score(out[j]) })
	return out
}

// Prune removes dead candidates from the store: expired ones, and
// not-found / no-config / unknown-error ones that have not been seen
// again within the expiry window. Keeping every dead record forever
// made this file grow without bound; a candidate that reappears is
// simply observed as new.
func (s *CandidateStore) Prune(before time.Time, expiryDays int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, c := range s.data.Candidates {
		switch c.Status {
		case CandidateExpired:
			if before.Sub(c.FirstSeenAt) > time.Duration(expiryDays)*24*time.Hour {
				delete(s.data.Candidates, id)
			}
		case CandidateNotFound, CandidateNoConfig, CandidateUnknown:
			if c.LastSeenAt.Before(before) {
				delete(s.data.Candidates, id)
			}
		}
	}
}
func score(c Candidate) int {
	rare := c.RareYield
	if rare > 10 {
		rare = 10
	}
	return c.Successes*100 + len(c.Origins)*20 + rare*15 - int(c.NoConfigCount)*30 - int(c.NotFoundCount)*50 + int(c.LastSeenAt.Unix()%17)
}

// RecordRareYield adds scarce-protocol configs seen in a candidate
// fetch to its promotion priority.
func (s *CandidateStore) RecordRareYield(id string, count int) {
	if count <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.data.Candidates[id]
	c.RareYield += count
	s.data.Candidates[id] = c
}
func (s *CandidateStore) Result(id string, status CandidateStatus, now time.Time, minSuccess int, minInterval time.Duration) Candidate {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.data.Candidates[id]
	now = now.UTC().Truncate(time.Hour)
	c.LastCheckedAt = now
	c.Status = status
	if status == CandidateQualified {
		if c.LastSuccessAt.IsZero() || now.Sub(c.LastSuccessAt) >= minInterval {
			c.Successes++
			c.LastSuccessAt = now
		}
		if c.Successes >= minSuccess {
			c.Status = CandidatePromoted
		}
	}
	if status == CandidateNoConfig {
		c.NoConfigCount++
	}
	if status == CandidateNotFound {
		c.NotFoundCount++
	}
	s.data.Candidates[id] = c
	return c
}

// Data returns a copy of the stored candidates.
func (s *CandidateStore) Data() CandidateData {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := CandidateData{Candidates: make(map[string]Candidate, len(s.data.Candidates))}
	for id, c := range s.data.Candidates {
		out.Candidates[id] = c
	}
	return out
}
func (s *CandidateStore) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := os.MkdirAll(filepath.Dir(s.path), 0755); e != nil {
		return e
	}
	b, e := json.Marshal(s.data)
	if e != nil {
		return e
	}
	tmp := s.path + ".next"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, s.path)
}

// DropSubscriptionTokens removes queued candidates whose value is a
// third-party subscription-panel link (/sub/<token>). Other source
// candidates are ordinary discovery and stay. It returns how many were
// removed.
// HashSourceOrigins rewrites origin labels of the form "source:<url>" to
// "source:<SourceID>". Older versions stored the full source URL there, and
// candidates.json is committed on every run; a subscription source URL can
// carry a personal token. It returns how many labels were rewritten.
func (s *CandidateStore) HashSourceOrigins() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := 0
	for id, candidate := range s.data.Candidates {
		legacy := false
		for origin := range candidate.Origins {
			if rest, ok := strings.CutPrefix(origin, "source:"); ok && strings.Contains(rest, "://") {
				legacy = true
				break
			}
		}
		if !legacy {
			continue
		}
		origins := make(map[string]time.Time, len(candidate.Origins))
		for origin, seenAt := range candidate.Origins {
			if rest, ok := strings.CutPrefix(origin, "source:"); ok && strings.Contains(rest, "://") {
				origin = "source:" + domain.SourceID(rest)
				changed++
			}
			if prev, exists := origins[origin]; !exists || seenAt.After(prev) {
				origins[origin] = seenAt
			}
		}
		candidate.Origins = origins
		s.data.Candidates[id] = candidate
	}
	return changed
}

func (s *CandidateStore) DropSubscriptionTokens() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := 0
	for id, candidate := range s.data.Candidates {
		if domain.ContainsSubscriptionToken(candidate.Value) {
			delete(s.data.Candidates, id)
			removed++
		}
	}
	return removed
}
