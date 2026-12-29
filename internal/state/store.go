package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

type Observation struct {
	Kind       domain.SourceKind `json:"kind"`
	Channel    string            `json:"channel,omitempty"`
	LastSeenAt time.Time         `json:"last_seen_at"`
}

type Entry struct {
	Value    string          `json:"value"`
	Protocol domain.Protocol `json:"protocol"`
	// Fingerprint repeats the map key; Save leaves it out (omitempty) and
	// Open fills it back from the key, which keeps configs.json smaller.
	Fingerprint  string                 `json:"fingerprint,omitempty"`
	FirstSeenAt  time.Time              `json:"first_seen_at"`
	LastSeenAt   time.Time              `json:"last_seen_at"`
	Observations map[string]Observation `json:"observations"`
}

type Data struct {
	CurrentDay string           `json:"current_day"`
	Entries    map[string]Entry `json:"entries"`
}

type Store struct {
	path string
	data Data
}

func Open(path string) (*Store, error) {
	store := &Store{path: path, data: Data{Entries: make(map[string]Entry)}}
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read state: %w", err)
	}
	if err := json.Unmarshal(content, &store.data); err != nil {
		return nil, fmt.Errorf("decode state: %w", err)
	}
	if store.data.Entries == nil {
		store.data.Entries = make(map[string]Entry)
	}
	// Files written by current versions omit the redundant fingerprint;
	// older ones still carry it. Fill it from the map key either way.
	for fingerprint, entry := range store.data.Entries {
		if entry.Fingerprint == "" {
			entry.Fingerprint = fingerprint
			store.data.Entries[fingerprint] = entry
		}
	}
	store.migrateChannels()
	return store, nil
}

// channelKey normalizes the channel of a Telegram observation to its plain
// username ("https://t.me/s/Name" -> "name"); other kinds keep theirs.
func channelKey(kind domain.SourceKind, channel string) string {
	if kind == domain.SourceTelegram {
		if name := domain.NormalizeChannelName(channel); name != "" {
			return name
		}
	}
	return strings.ToLower(strings.TrimSpace(channel))
}

// migrateChannels rewrites observations saved by older versions, which
// stored the whole channel URL, to plain channel names. Two observations
// that collapse into one keep the most recent sighting. It returns how many
// observations changed.
func (s *Store) migrateChannels() int {
	changed := 0
	for fingerprint, entry := range s.data.Entries {
		dirty := false
		for key, observation := range entry.Observations {
			channel := channelKey(observation.Kind, observation.Channel)
			newKey := string(observation.Kind) + ":" + channel
			if channel == observation.Channel && newKey == key {
				continue
			}
			dirty = true
			changed++
			delete(entry.Observations, key)
			observation.Channel = channel
			if existing, ok := entry.Observations[newKey]; ok && existing.LastSeenAt.After(observation.LastSeenAt) {
				observation = existing
			}
			entry.Observations[newKey] = observation
		}
		if dirty {
			s.data.Entries[fingerprint] = entry
		}
	}
	return changed
}

func (s *Store) Data() Data               { return s.data }
func (s *Store) SetCurrentDay(day string) { s.data.CurrentDay = day }

func (s *Store) Upsert(config domain.ParsedConfig, kind domain.SourceKind, channel string, at time.Time) bool {
	// Sightings only need day granularity (daily windows, retention).
	// Full timestamps rewrote every seen entry on every run and bloated
	// the repository history; a stable date keeps unchanged entries
	// byte-identical between runs.
	at = at.UTC().Truncate(24 * time.Hour)
	entry, exists := s.data.Entries[config.Fingerprint]
	if !exists {
		entry = Entry{Value: config.Value, Protocol: config.Protocol, Fingerprint: config.Fingerprint, FirstSeenAt: at, Observations: make(map[string]Observation)}
	}
	entry.LastSeenAt = at
	if entry.Observations == nil {
		entry.Observations = make(map[string]Observation)
	}
	channel = channelKey(kind, channel)
	key := string(kind) + ":" + channel
	entry.Observations[key] = Observation{Kind: kind, Channel: channel, LastSeenAt: at}
	s.data.Entries[config.Fingerprint] = entry
	return !exists
}

func (s *Store) Prune(before time.Time) {
	for fingerprint, entry := range s.data.Entries {
		if entry.LastSeenAt.Before(before) {
			delete(s.data.Entries, fingerprint)
		}
	}
}

func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	// Compact JSON: this file is rewritten and committed every run;
	// indentation alone added ~1.2 MB of churn per commit.
	// Entries are keyed by fingerprint, so the copy inside each entry is
	// dropped when saving (about 5.5 MB of configs.json at 68k entries).
	// The in-memory entries keep their Fingerprint.
	trimmed := make(map[string]Entry, len(s.data.Entries))
	for fingerprint, entry := range s.data.Entries {
		if entry.Fingerprint == fingerprint {
			entry.Fingerprint = ""
		}
		trimmed[fingerprint] = entry
	}
	content, err := json.Marshal(Data{CurrentDay: s.data.CurrentDay, Entries: trimmed})
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	temporary := s.path + ".next"
	if err := os.WriteFile(temporary, content, 0600); err != nil {
		return fmt.Errorf("write state: %w", err)
	}
	if err := os.Rename(temporary, s.path); err != nil {
		return fmt.Errorf("publish state: %w", err)
	}
	return nil
}

func EntriesForWindow(data Data, start, end time.Time) []Entry {
	entries := make([]Entry, 0)
	for _, entry := range data.Entries {
		for _, observation := range entry.Observations {
			if !observation.LastSeenAt.Before(start) && observation.LastSeenAt.Before(end) {
				entries = append(entries, entry)
				break
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Fingerprint < entries[j].Fingerprint })
	return entries
}

// DropNonConfigs removes entries whose value is not a config: http(s) web
// pages, subscription links and bare host:port URLs saved by older
// versions, and any value carrying a third-party /sub/<token> link. It
// returns how many entries were removed.
func (s *Store) DropNonConfigs() int {
	removed := 0
	for fingerprint, entry := range s.data.Entries {
		if domain.IsNonConfigValue(entry.Value) {
			delete(s.data.Entries, fingerprint)
			removed++
		}
	}
	return removed
}
