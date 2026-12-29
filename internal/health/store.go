package health

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive_no_config"
	StatusNotFound Status = "not_found"
	StatusUnknown  Status = "unknown_error"
	StatusDormant  Status = "dormant"
)

type Record struct {
	Status              Status    `json:"status"`
	LastCheckedAt       time.Time `json:"last_checked_at"`
	LastSuccessfulAt    time.Time `json:"last_successful_at,omitempty"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	LastError           string    `json:"last_error,omitempty"`

	// Quality fields are written by the collect pipeline from real
	// connectivity tests of the configs each channel posted.
	TestedConfigs    int       `json:"tested_configs,omitempty"`
	WorkingConfigs   int       `json:"working_configs,omitempty"`
	WorkingRatio     float64   `json:"working_ratio,omitempty"`
	QualityCheckedAt time.Time `json:"quality_checked_at,omitempty"`
	AutoDisabledAt   time.Time `json:"auto_disabled_at,omitempty"`
}

type Data struct {
	Channels map[string]Record `json:"channels"`
	Sources  map[string]Record `json:"sources"`
}
type Store struct {
	path string
	data Data
	// migrated counts records an older version stored under the raw source
	// URL; Open re-keys them under the source ID and RedactErrors reports
	// them so the caller still rewrites the file (collect and purge both
	// save only when RedactErrors reports work).
	migrated int
}

func Open(path string) (*Store, error) {
	store := &Store{path: path, data: Data{Channels: map[string]Record{}, Sources: map[string]Record{}}}
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read health state: %w", err)
	}
	if err := json.Unmarshal(content, &store.data); err != nil {
		return nil, fmt.Errorf("decode health state: %w", err)
	}
	if store.data.Channels == nil {
		store.data.Channels = map[string]Record{}
	}
	if store.data.Sources == nil {
		store.data.Sources = map[string]Record{}
	}
	store.migrated = store.migrateSourceKeys()
	return store, nil
}

// sourceKey is where a source's health record is stored: its short source ID,
// never its URL. Most sources are subscription links that carry a personal
// token, and health.json is committed to the repository on every run.
func sourceKey(url string) string {
	url = strings.TrimSpace(url)
	if isSourceKey(url) {
		return url
	}
	return domain.SourceID(url)
}

// isSourceKey reports whether s has the shape of a domain.SourceID value
// ("src-" followed by 10 lowercase hex digits).
func isSourceKey(s string) bool {
	if len(s) != len("src-")+10 || !strings.HasPrefix(s, "src-") {
		return false
	}
	for _, r := range s[len("src-"):] {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// migrateSourceKeys re-keys records that an older version stored under the
// raw source URL. The error text of such a record is redacted against its
// URL at the same time. When a record already exists under the ID, the one
// checked more recently wins. It returns how many legacy keys were found.
func (s *Store) migrateSourceKeys() int {
	migrated := 0
	for key, record := range s.data.Sources {
		if isSourceKey(key) {
			continue
		}
		delete(s.data.Sources, key)
		migrated++
		record.LastError = domain.RedactSourceURL(record.LastError, key)
		id := sourceKey(key)
		if existing, ok := s.data.Sources[id]; ok && !record.LastCheckedAt.After(existing.LastCheckedAt) {
			continue
		}
		s.data.Sources[id] = record
	}
	return migrated
}

func (s *Store) Channel(name string) (Record, bool) {
	record, ok := s.data.Channels[name]
	return record, ok
}
func (s *Store) Source(url string) (Record, bool) {
	record, ok := s.data.Sources[sourceKey(url)]
	return record, ok
}
func (s *Store) UpdateChannel(name string, status Status, errorText string, at time.Time) {
	s.data.Channels[name] = update(s.data.Channels[name], status, errorText, at)
}
func (s *Store) UpdateSource(url string, status Status, errorText string, at time.Time) {
	key := sourceKey(url)
	// Fetch errors embed the URL (net/http and fetch.HTTPError both do), so
	// the text is redacted against the URL before it is ever stored.
	s.data.Sources[key] = update(s.data.Sources[key], status, domain.RedactSourceURL(errorText, url), at)
}
func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	content, err := json.Marshal(s.data)
	if err != nil {
		return err
	}
	temporary := s.path + ".next"
	if err := os.WriteFile(temporary, content, 0600); err != nil {
		return err
	}
	return os.Rename(temporary, s.path)
}

func update(previous Record, status Status, errorText string, at time.Time) Record {
	next := Record{Status: status, LastCheckedAt: at, LastSuccessfulAt: previous.LastSuccessfulAt,
		TestedConfigs: previous.TestedConfigs, WorkingConfigs: previous.WorkingConfigs, WorkingRatio: previous.WorkingRatio,
		QualityCheckedAt: previous.QualityCheckedAt, AutoDisabledAt: previous.AutoDisabledAt}
	if status != StatusActive {
		// Every non-active outcome counts toward quarantine, not just
		// unknown errors: a 404 source is as dead as a timing-out one.
		next.ConsecutiveFailures = previous.ConsecutiveFailures + 1
		next.LastError = errorText
		return next
	}
	next.ConsecutiveFailures = 0
	if status == StatusActive {
		next.LastSuccessfulAt = at
	}
	return next
}

func (s *Store) Data() Data { return s.data }

// Quarantine policy: a source or channel that keeps failing, or a channel
// whose tested configs never work, is skipped by the 20-minute collect
// scan and probed once a day instead. A successful probe clears the
// failure count, so recovery is automatic; nothing is deleted and the
// config files keep listing the entry as enabled.
const (
	QuarantineFailureThreshold = 5
	QuarantineProbeInterval    = 24 * time.Hour
	ZeroYieldMinSamples        = 15
)

// QuarantineReason reports whether the record is quarantined and why.
func (r Record) QuarantineReason(now time.Time) (bool, string) {
	if r.ConsecutiveFailures >= QuarantineFailureThreshold {
		return true, "consecutive failures"
	}
	// Already-dead entries (404 or no configs, no success in a week or
	// ever) quarantine immediately instead of after five more scans;
	// their daily probe still reactivates them if they return.
	if (r.Status == StatusNotFound || r.Status == StatusInactive) &&
		(r.LastSuccessfulAt.IsZero() || now.Sub(r.LastSuccessfulAt) > 7*24*time.Hour) {
		return true, "dead: " + string(r.Status)
	}
	if r.TestedConfigs >= ZeroYieldMinSamples && r.WorkingConfigs == 0 {
		return true, "zero working configs"
	}
	return false, ""
}

// SkipScan reports whether collect should skip this entry now: it is
// quarantined and its daily probe is not due yet.
func (r Record) SkipScan(now time.Time) bool {
	quarantined, _ := r.QuarantineReason(now)
	return quarantined && now.Sub(r.LastCheckedAt) < QuarantineProbeInterval
}

func ShouldDormant(record Record, now time.Time, days int) bool {
	if record.Status == StatusDormant {
		return true
	}
	cutoff := now.AddDate(0, 0, -days)
	if !record.LastSuccessfulAt.IsZero() {
		return record.LastSuccessfulAt.Before(cutoff)
	}
	return !record.LastCheckedAt.IsZero() && record.LastCheckedAt.Before(cutoff)
}
func (s *Store) MarkChannelDormant(name string, now time.Time) {
	record := s.data.Channels[name]
	record.Status = StatusDormant
	record.LastCheckedAt = now
	s.data.Channels[name] = record
}
func (s *Store) MarkSourceDormant(url string, now time.Time) {
	key := sourceKey(url)
	record := s.data.Sources[key]
	record.Status = StatusDormant
	record.LastCheckedAt = now
	s.data.Sources[key] = record
}

// SetChannelQuality records the working ratio of a channel's tested configs.
func (s *Store) SetChannelQuality(name string, tested, working int, at time.Time) {
	record := s.data.Channels[name]
	record.TestedConfigs = tested
	record.WorkingConfigs = working
	record.WorkingRatio = 0
	if tested > 0 {
		record.WorkingRatio = float64(working) / float64(tested)
	}
	record.QualityCheckedAt = at
	s.data.Channels[name] = record
}

// MarkChannelAutoDisabled records that the quality policy disabled a channel.
func (s *Store) MarkChannelAutoDisabled(name string, at time.Time) {
	record := s.data.Channels[name]
	record.AutoDisabledAt = at
	s.data.Channels[name] = record
}

// RedactErrors rewrites saved error texts so they never hold a source URL
// or a third-party /sub/<token> link, and reports records re-keyed from a
// legacy URL key by Open. Older versions saved raw fetch errors, which embed
// the URL. It returns how many records changed.
func (s *Store) RedactErrors() int {
	changed := s.migrated
	s.migrated = 0
	for key, record := range s.data.Sources {
		// The key is the source ID, not the URL; an error that still names
		// the URL is handled when the record is written (UpdateSource) and
		// when a legacy record is re-keyed (migrateSourceKeys).
		if redacted := domain.RedactSubscriptionTokens(record.LastError); redacted != record.LastError {
			record.LastError = redacted
			s.data.Sources[key] = record
			changed++
		}
	}
	for key, record := range s.data.Channels {
		if redacted := domain.RedactSubscriptionTokens(record.LastError); redacted != record.LastError {
			record.LastError = redacted
			s.data.Channels[key] = record
			changed++
		}
	}
	return changed
}
