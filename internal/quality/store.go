// Package quality runs the phase 2 pipeline after collection: real
// connectivity tests (Xray-core or the built-in dialers), per-config history
// and scoring, GeoIP, clean IP checks, channel scoring and the extra outputs.
package quality

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// Result is one connectivity test outcome. It is stored compactly because a
// run keeps history for thousands of configs.
type Result struct {
	At     int64 `json:"t"`
	OK     bool  `json:"ok"`
	Millis int   `json:"ms,omitempty"`
}

// Record is the quality history of one de-duplicated config identity.
type Record struct {
	Value               string          `json:"value"`
	Protocol            domain.Protocol `json:"protocol"`
	Server              string          `json:"server"`
	Channels            []string        `json:"channels,omitempty"`
	FirstSeen           time.Time       `json:"first_seen"`
	LastSeen            time.Time       `json:"last_seen"`
	History             []Result        `json:"history,omitempty"`
	ConsecutiveFailures int             `json:"consecutive_failures,omitempty"`
	RemovedAt           time.Time       `json:"removed_at,omitempty"`
	Engine              string          `json:"engine,omitempty"`
	Unsupported         string          `json:"unsupported,omitempty"`
	UnsupportedAt       time.Time       `json:"unsupported_at,omitempty"`
	IP                  string          `json:"ip,omitempty"`
	// Exit IP seen through the tunnel (phase 3); may differ from IP when the
	// server is a CDN or relay.
	ExitIP  string    `json:"exit_ip,omitempty"`
	ExitLoc string    `json:"exit_loc,omitempty"`
	ExitAt  time.Time `json:"exit_at,omitempty"`
	// AI-readiness result (ok, blocked or unknown) and per-probe verdicts.
	AIStatus string            `json:"ai,omitempty"`
	AIProbes map[string]string `json:"ai_probes,omitempty"`
	AIAt     time.Time         `json:"ai_at,omitempty"`
}

// MarshalJSON writes the optional timestamps only when they are set.
// time.Time does not honour omitempty, so a plain struct wrote
// "0001-01-01T00:00:00Z" for every unset field; at 55k records the four
// optional stamps cost about 7 MB of quality.json. Older files that still
// carry the zero values decode unchanged.
func (r Record) MarshalJSON() ([]byte, error) {
	type recordAlias Record
	type wire struct {
		recordAlias
		RemovedAt     *time.Time `json:"removed_at,omitempty"`
		UnsupportedAt *time.Time `json:"unsupported_at,omitempty"`
		ExitAt        *time.Time `json:"exit_at,omitempty"`
		AIAt          *time.Time `json:"ai_at,omitempty"`
	}
	w := wire{recordAlias: recordAlias(r)}
	set := func(t time.Time) *time.Time {
		if t.IsZero() {
			return nil
		}
		return &t
	}
	w.RemovedAt = set(r.RemovedAt)
	w.UnsupportedAt = set(r.UnsupportedAt)
	w.ExitAt = set(r.ExitAt)
	w.AIAt = set(r.AIAt)
	return json.Marshal(w)
}

// ReputationIP is the address used for country and reputation: the exit IP
// when known, otherwise the resolved server IP.
func (r *Record) ReputationIP() string {
	if r.ExitIP != "" {
		return r.ExitIP
	}
	return r.IP
}

// Data is the persisted quality state.
type Data struct {
	Version          int                `json:"version"`
	Records          map[string]*Record `json:"records"`
	LastTelegramPost time.Time          `json:"last_telegram_post,omitempty"`
}

// Store persists Data as JSON.
type Store struct {
	path string
	Data Data
}

// OpenStore loads the store, starting empty when the file does not exist.
func OpenStore(path string) (*Store, error) {
	store := &Store{path: path, Data: Data{Version: 1, Records: map[string]*Record{}}}
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read quality state: %w", err)
	}
	if err := json.Unmarshal(content, &store.Data); err != nil {
		return nil, fmt.Errorf("decode quality state: %w", err)
	}
	if store.Data.Records == nil {
		store.Data.Records = map[string]*Record{}
	}
	return store, nil
}

// Save writes the store atomically.
// DropNonConfigs removes records whose value is not a config (an http(s)
// web or subscription link, or a value carrying a third-party /sub/<token>
// link). It returns how many records were removed.
func (s *Store) DropNonConfigs() int {
	removed := 0
	for key, record := range s.Data.Records {
		if record == nil || domain.IsNonConfigValue(record.Value) {
			delete(s.Data.Records, key)
			removed++
		}
	}
	return removed
}

func (s *Store) Save() error {
	return writeJSONAtomic(s.path, s.Data, false)
}

func writeJSONAtomic(path string, value any, indent bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	var content []byte
	var err error
	if indent {
		content, err = json.MarshalIndent(value, "", "  ")
	} else {
		content, err = json.Marshal(value)
	}
	if err != nil {
		return err
	}
	temporary := path + ".next"
	if err := os.WriteFile(temporary, content, 0644); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// Record adds a test result, trims history and applies the removal policy.
func (r *Record) AddResult(result Result, historySize, removeAfter int) {
	if historySize < 1 {
		historySize = 1
	}
	r.History = append(r.History, result)
	if len(r.History) > historySize {
		r.History = append([]Result(nil), r.History[len(r.History)-historySize:]...)
	}
	if result.OK {
		r.ConsecutiveFailures = 0
		r.RemovedAt = time.Time{}
		return
	}
	r.ConsecutiveFailures++
	if r.ConsecutiveFailures >= removeAfter && r.RemovedAt.IsZero() {
		r.RemovedAt = time.Unix(result.At, 0).UTC()
	}
}

// Last returns the latest result.
func (r *Record) Last() (Result, bool) {
	if len(r.History) == 0 {
		return Result{}, false
	}
	return r.History[len(r.History)-1], true
}

// LastSuccess returns the time of the latest successful result.
func (r *Record) LastSuccess() time.Time {
	for i := len(r.History) - 1; i >= 0; i-- {
		if r.History[i].OK {
			return time.Unix(r.History[i].At, 0).UTC()
		}
	}
	return time.Time{}
}

// LatencyMillis is the median latency of the successful recent results.
func (r *Record) LatencyMillis() int {
	values := make([]int, 0, len(r.History))
	for _, item := range r.History {
		if item.OK && item.Millis > 0 {
			values = append(values, item.Millis)
		}
	}
	if len(values) == 0 {
		return 0
	}
	sort.Ints(values)
	return values[len(values)/2]
}

// Working reports whether the latest test succeeded recently and the config
// is not removed.
func (r *Record) Working(now time.Time, maxAge time.Duration) bool {
	last, ok := r.Last()
	if !ok || !last.OK || !r.RemovedAt.IsZero() {
		return false
	}
	return now.Sub(time.Unix(last.At, 0)) <= maxAge
}

// Stable reports whether the record has at least minTests results, the
// last minTests all passed, and the share of passed results is at least
// minRate.
func Stable(r *Record, minTests int, minRate float64) bool {
	if r == nil || minTests <= 0 || len(r.History) < minTests {
		return false
	}
	passed := 0
	for index, item := range r.History {
		if item.OK {
			passed++
		} else if index >= len(r.History)-minTests {
			return false
		}
	}
	return float64(passed)/float64(len(r.History)) >= minRate
}

// Score combines success rate (55%), latency (25%) and freshness of the
// last success (20%) into a value between 0 and 1. No component
// saturates: the rate carries a small prior so one lucky test is not a
// perfect record, and the latency curve keeps distinguishing below
// 100ms instead of flattening to 1 — with the old formula every fresh,
// once-tested, sub-100ms config scored exactly 1 and ranking between
// strong configs was arbitrary.
func (r *Record) Score(now time.Time) float64 {
	if len(r.History) == 0 {
		return 0
	}
	successes := 0
	for _, item := range r.History {
		if item.OK {
			successes++
		}
	}
	if successes == 0 {
		return 0
	}
	// Bayesian smoothing towards 1/2: 1/1 -> 0.60, 5/5 -> 0.78,
	// 20/20 -> 0.92; a long clean history still approaches 1.
	rate := (float64(successes) + 2) / (float64(len(r.History)) + 4)
	latency := float64(r.LatencyMillis())
	// 30ms -> 0.83, 100ms -> 0.60, 250ms -> 0.38, 1000ms -> 0.13.
	latencyScore := 1 / (1 + latency/150)
	freshness := 1 - clamp(now.Sub(r.LastSuccess()).Hours()/24, 0, 1)
	score := 0.55*rate + 0.25*latencyScore + 0.20*freshness
	return math.Round(score*10000) / 10000
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

// Prune drops records that were not collected within the retention window.
func (s *Store) Prune(before time.Time) int {
	removed := 0
	for key, record := range s.Data.Records {
		if record == nil || record.LastSeen.Before(before) {
			delete(s.Data.Records, key)
			removed++
		}
	}
	return removed
}
