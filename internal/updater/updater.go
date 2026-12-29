// Package updater provides automatic update functionality for subscriptions
package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/logging"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/notification"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/parser"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/repository"
)

// SubscriptionState tracks the state of a subscription
type SubscriptionState struct {
	// Source is the subscription's short source ID (domain.SourceID). The URL
	// is never stored here: a subscription link can carry a personal token,
	// and this struct is written to updater_state.json and passed to logs and
	// notification channels.
	Source         string    `json:"source"`
	LastUpdate     time.Time `json:"last_update"`
	LastHash       string    `json:"last_hash"`
	LastConfigs    int       `json:"last_configs"`
	CurrentHash    string    `json:"current_hash"`
	CurrentConfigs int       `json:"current_configs"`
	Updated        bool      `json:"updated"`
	Error          string    `json:"error,omitempty"`
}

// UpdaterConfig holds configuration for the updater
type UpdaterConfig struct {
	CheckInterval  time.Duration `json:"check_interval"`
	MaxRetries     int           `json:"max_retries"`
	NotifyOnUpdate bool          `json:"notify_on_update"`
	NotifyOnError  bool          `json:"notify_on_error"`
}

// LoadUpdaterConfig loads the updater configuration from a JSON file.
// A missing file falls back to the built-in defaults. In the JSON file
// "check_interval" is expressed in hours, which is what config/updater.json
// uses.
func LoadUpdaterConfig(path string) (UpdaterConfig, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return UpdaterConfig{
			CheckInterval:  24 * time.Hour,
			MaxRetries:     3,
			NotifyOnUpdate: true,
			NotifyOnError:  true,
		}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return UpdaterConfig{}, err
	}

	// Intermediate representation: the on-disk format stores the interval in
	// hours while UpdaterConfig keeps a duration.
	var raw struct {
		CheckIntervalHours float64 `json:"check_interval"`
		MaxRetries         int     `json:"max_retries"`
		NotifyOnUpdate     bool    `json:"notify_on_update"`
		NotifyOnError      bool    `json:"notify_on_error"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return UpdaterConfig{}, err
	}

	cfg := UpdaterConfig{
		CheckInterval:  time.Duration(raw.CheckIntervalHours * float64(time.Hour)),
		MaxRetries:     raw.MaxRetries,
		NotifyOnUpdate: raw.NotifyOnUpdate,
		NotifyOnError:  raw.NotifyOnError,
	}
	if raw.CheckIntervalHours == 0 {
		cfg.CheckInterval = 24 * time.Hour
	}

	return cfg, nil
}

// SaveUpdaterConfig saves the updater configuration to a JSON file
func SaveUpdaterConfig(cfg UpdaterConfig, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	payload := struct {
		CheckInterval  float64 `json:"check_interval"`
		MaxRetries     int     `json:"max_retries"`
		NotifyOnUpdate bool    `json:"notify_on_update"`
		NotifyOnError  bool    `json:"notify_on_error"`
	}{
		CheckInterval:  cfg.CheckInterval.Hours(),
		MaxRetries:     cfg.MaxRetries,
		NotifyOnUpdate: cfg.NotifyOnUpdate,
		NotifyOnError:  cfg.NotifyOnError,
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// Updater manages automatic updates of subscriptions
type Updater struct {
	config    UpdaterConfig
	paths     config.Paths
	logger    *logging.Logger
	notifier  *notification.MultiNotifier
	client    *fetch.Client
	stateFile string
	states    map[string]SubscriptionState
	mu        sync.RWMutex
	stopChan  chan struct{}
	wg        sync.WaitGroup
	startTime time.Time
}

// NewUpdater creates a new updater instance
func NewUpdater(cfg UpdaterConfig, paths config.Paths, logger *logging.Logger, notifier *notification.MultiNotifier) (*Updater, error) {
	// Set defaults
	if cfg.CheckInterval <= 0 {
		cfg.CheckInterval = 24 * time.Hour
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 3
	}

	// Create fetch client
	client, err := fetch.NewClient(fetch.DefaultConfig())
	if err != nil {
		return nil, fmt.Errorf("failed to create fetch client: %w", err)
	}

	// Create state file path
	stateFile := filepath.Join(paths.DataDir, "state", "updater_state.json")

	u := &Updater{
		config:    cfg,
		paths:     paths,
		logger:    logger,
		notifier:  notifier,
		client:    client,
		stateFile: stateFile,
		states:    make(map[string]SubscriptionState),
		stopChan:  make(chan struct{}),
		startTime: time.Now().UTC(),
	}

	// Load previous state
	if err := u.loadState(); err != nil {
		logger.Warn("failed to load updater state", "error", err)
	}

	return u, nil
}

// Start starts the updater
func (u *Updater) Start(ctx context.Context) error {
	u.logger.Info("starting subscription updater", "interval", u.config.CheckInterval)

	// Initial update
	if err := u.updateAll(ctx); err != nil {
		u.logger.Error("initial update failed", "error", err)
	}

	// Periodic updates
	u.wg.Add(1)
	go func() {
		defer u.wg.Done()

		ticker := time.NewTicker(u.config.CheckInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-u.stopChan:
				return
			case <-ticker.C:
				if err := u.updateAll(ctx); err != nil {
					u.logger.Error("periodic update failed", "error", err)
				}
			}
		}
	}()

	return nil
}

// Stop stops the updater
func (u *Updater) Stop() {
	close(u.stopChan)
	u.wg.Wait()

	// Save state before stopping
	if err := u.saveState(); err != nil {
		u.logger.Error("failed to save updater state on stop", "error", err)
	}

	u.logger.Info("subscription updater stopped")
}

// updateAll updates all subscriptions
func (u *Updater) updateAll(ctx context.Context) error {
	u.logger.Debug("starting update cycle")

	// Load subscriptions
	sources, err := repository.LoadSources(u.paths.SourcesFile())
	if err != nil {
		return fmt.Errorf("failed to load sources: %w", err)
	}

	// Filter enabled subscriptions
	var subscriptions []domain.Source
	for _, source := range sources {
		if source.Enabled && source.Kind == domain.SourceSubscription {
			subscriptions = append(subscriptions, source)
		}
	}

	if len(subscriptions) == 0 {
		u.logger.Info("no enabled subscriptions to update")
		return nil
	}

	u.logger.Info("updating subscriptions", "count", len(subscriptions))

	// Update each subscription
	for _, sub := range subscriptions {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := u.updateSubscription(ctx, sub); err != nil {
			// Fetch errors embed the URL; neither the log nor the notification
			// may carry it, so both get the source ID and a redacted error.
			sourceID := domain.SourceID(sub.URL)
			errText := domain.RedactSourceURL(err.Error(), sub.URL)
			u.logger.Error("failed to update subscription", "source", sourceID, "error", errText)

			// Send notification if configured
			if u.config.NotifyOnError && u.notifier != nil {
				go func() {
					if err := u.notifier.Send(ctx, "خطا در آپدیت ساب", map[string]interface{}{
						"source": sourceID,
						"error":  errText,
						"time":   time.Now().Format(time.RFC3339),
					}); err != nil {
						u.logger.Error("failed to send error notification", "error", err)
					}
				}()
			}
		}
	}

	// Save state
	if err := u.saveState(); err != nil {
		u.logger.Error("failed to save updater state", "error", err)
	}

	return nil
}

// updateSubscription updates a single subscription. The state lock is only
// held around map access, never across the network fetch, and every value
// the async notification needs is copied before the goroutine starts.
func (u *Updater) updateSubscription(ctx context.Context, sub domain.Source) error {
	id := domain.SourceID(sub.URL)
	u.mu.RLock()
	state, exists := u.states[id]
	u.mu.RUnlock()
	if !exists {
		state = SubscriptionState{
			Source:     id,
			LastUpdate: time.Now().UTC(),
		}
	}

	// Fetch the subscription content (without holding the lock).
	content, err := u.fetchSubscription(ctx, sub.URL)
	if err != nil {
		// Fetch errors embed the URL (net/http does); redact before storing.
		state.Error = domain.RedactSourceURL(err.Error(), sub.URL)
		u.mu.Lock()
		u.states[id] = state
		u.mu.Unlock()
		return err
	}

	// Calculate hash of content
	currentHash := hashContent(content)

	// A state file written before the SHA-256 change stores the legacy hash.
	// When the content still matches it, migrate the stored hash instead of
	// reporting a change that is only a change of hash format.
	if isLegacyHash(state.LastHash) && state.LastHash == legacyHashContent(content) {
		state.LastHash = currentHash
		state.CurrentHash = currentHash
	}

	// Check if content has changed
	if state.LastHash == currentHash {
		state.Updated = false
		u.mu.Lock()
		u.states[id] = state
		u.mu.Unlock()
		return nil
	}

	// Content has changed!
	state.LastHash = currentHash
	state.CurrentHash = currentHash
	state.LastUpdate = time.Now().UTC()
	state.Updated = true
	state.Error = ""

	// Count configs in the new content
	configs, _ := parser.Extract(string(content), true)
	state.CurrentConfigs = len(configs)

	// If this is the first time, set last configs
	if state.LastConfigs == 0 && state.CurrentConfigs > 0 {
		state.LastConfigs = state.CurrentConfigs
	}
	// The change is measured against the previous run's count, and the new
	// count is persisted as the baseline for the next run. (Previously
	// LastConfigs was updated on the local copy after the map had been
	// written, so every run reported the whole list as "new".)
	change := state.CurrentConfigs - state.LastConfigs
	state.LastConfigs = state.CurrentConfigs
	newConfigs := state.CurrentConfigs

	u.mu.Lock()
	u.states[id] = state
	u.mu.Unlock()

	// Save the new content to file
	if err := u.saveSubscriptionContent(sub.URL, content); err != nil {
		u.logger.Error("failed to save subscription content", "source", id, "error", domain.RedactSourceURL(err.Error(), sub.URL))
	}

	// Send notification if configured. Only copied values are captured: the
	// closure must not read `state` while the function is still running.
	if u.config.NotifyOnUpdate && u.notifier != nil {
		go func() {
			if err := u.notifier.Send(ctx, "سب آپدیت شد!", map[string]interface{}{
				"source":      id,
				"new_configs": newConfigs,
				"change":      change,
				"time":        time.Now().Format(time.RFC3339),
			}); err != nil {
				u.logger.Error("failed to send update notification", "error", err)
			}
		}()
	}

	return nil
}

// fetchSubscription fetches the content of a subscription URL
func (u *Updater) fetchSubscription(ctx context.Context, url string) ([]byte, error) {
	var lastErr error

	for attempt := 0; attempt <= u.config.MaxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}

		response, err := u.client.Get(ctx, url, nil)
		if err != nil {
			lastErr = err
			continue
		}

		if response.StatusCode >= 200 && response.StatusCode < 300 {
			return response.Body, nil
		}

		lastErr = fmt.Errorf("HTTP %d", response.StatusCode)
	}

	return nil, lastErr
}

// saveSubscriptionContent saves the content of a subscription to a file
// named after the source ID: the URL itself can carry a token, so it is
// never part of the file name.
func (u *Updater) saveSubscriptionContent(url string, content []byte) error {
	filename := domain.SourceID(url) + ".txt"
	subDir := filepath.Join(u.paths.DataDir, "subscriptions")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(subDir, 0755); err != nil {
		return err
	}

	// Save to file
	path := filepath.Join(subDir, filename)
	tmpPath := path + ".tmp"

	if err := os.WriteFile(tmpPath, content, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, path)
}

// loadState loads the updater state from file
func (u *Updater) loadState() error {
	data, err := os.ReadFile(u.stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var raw map[string]legacySubscriptionState
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	u.states = decodeStates(raw)
	return nil
}

// legacySubscriptionState is the on-disk entry written by older versions:
// the map key and the "url" field held the full subscription URL.
type legacySubscriptionState struct {
	URL string `json:"url"`
	SubscriptionState
}

// decodeStates reads the state file, accepting both the current shape (map
// keyed by source ID, "source" field) and the legacy one (URL key and "url"
// field). Legacy entries are re-keyed and their error text redacted against
// the URL, so no URL survives the next save.
func decodeStates(raw map[string]legacySubscriptionState) map[string]SubscriptionState {
	states := make(map[string]SubscriptionState, len(raw))
	for key, entry := range raw {
		state := entry.SubscriptionState
		legacyURL := entry.URL
		if legacyURL == "" && state.Source == "" && !domain.IsSourceID(key) {
			// Old entry without a "url" field: the map key was the URL.
			legacyURL = key
		}
		if state.Source == "" {
			if legacyURL != "" {
				state.Source = domain.SourceID(legacyURL)
			} else {
				state.Source = key
			}
		}
		if legacyURL != "" {
			state.Error = domain.RedactSourceURL(state.Error, legacyURL)
		} else {
			state.Error = domain.RedactSubscriptionTokens(state.Error)
		}
		if prev, exists := states[state.Source]; exists && prev.LastUpdate.After(state.LastUpdate) {
			continue
		}
		states[state.Source] = state
	}
	return states
}

// stateSnapshot copies the state map. The caller must hold u.mu (read or
// write).
func (u *Updater) stateSnapshot() map[string]SubscriptionState {
	states := make(map[string]SubscriptionState, len(u.states))
	for k, v := range u.states {
		states[k] = v
	}
	return states
}

// saveState saves the updater state to file. The map is snapshotted under
// the read lock so a concurrent update (or Stop during an update cycle)
// cannot race with the marshal.
func (u *Updater) saveState() error {
	u.mu.RLock()
	states := u.stateSnapshot()
	u.mu.RUnlock()
	return u.writeState(states)
}

// saveStateLocked is saveState for callers that already hold u.mu's write
// lock (AddSubscription/RemoveSubscription); taking the read lock again
// there would deadlock.
func (u *Updater) saveStateLocked() error {
	return u.writeState(u.stateSnapshot())
}

// writeState atomically writes a state snapshot to disk.
func (u *Updater) writeState(states map[string]SubscriptionState) error {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(u.stateFile), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(states, "", "  ")
	if err != nil {
		return err
	}

	tmpPath := u.stateFile + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, u.stateFile)
}

// GetState returns the state of a subscription
func (u *Updater) GetState(url string) (SubscriptionState, bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	state, exists := u.states[domain.SourceID(url)]
	return state, exists
}

// GetAllStates returns the state of all subscriptions
func (u *Updater) GetAllStates() map[string]SubscriptionState {
	u.mu.RLock()
	defer u.mu.RUnlock()

	// Create a copy
	states := make(map[string]SubscriptionState)
	for k, v := range u.states {
		states[k] = v
	}
	return states
}

// GetUpdatedSubscriptions returns subscriptions that were updated in the last cycle
func (u *Updater) GetUpdatedSubscriptions() []SubscriptionState {
	u.mu.RLock()
	defer u.mu.RUnlock()

	var updated []SubscriptionState
	for _, state := range u.states {
		if state.Updated {
			updated = append(updated, state)
		}
	}
	return updated
}

// ResetUpdatedFlags resets the updated flags for all subscriptions
func (u *Updater) ResetUpdatedFlags() {
	u.mu.Lock()
	defer u.mu.Unlock()

	for url, state := range u.states {
		state.Updated = false
		u.states[url] = state
	}
}

// hashContent returns a SHA-256 digest of content, prefixed with its
// algorithm so it can be told apart from hashes stored by older versions.
func hashContent(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// legacyHashContent is the hash older versions stored in updater_state.json:
// the sum of all bytes and the length. It is kept only to recognise
// unchanged content in old state files; it collides for reordered content.
func legacyHashContent(content []byte) string {
	var sum uint32
	for _, b := range content {
		sum += uint32(b)
	}
	return fmt.Sprintf("%d-%d", sum, len(content))
}

// isLegacyHash reports whether h has the old "sum-length" form.
func isLegacyHash(h string) bool {
	sum, length, ok := strings.Cut(h, "-")
	if !ok || sum == "" || length == "" {
		return false
	}
	for _, part := range []string{sum, length} {
		for _, r := range part {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

// UpdateSubscriptionNow updates a specific subscription immediately
func (u *Updater) UpdateSubscriptionNow(ctx context.Context, url string) error {
	// Load subscriptions to find the one with matching URL
	sources, err := repository.LoadSources(u.paths.SourcesFile())
	if err != nil {
		return err
	}

	for _, sub := range sources {
		if sub.URL == url {
			return u.updateSubscription(ctx, sub)
		}
	}

	return fmt.Errorf("subscription not found: %s", domain.SourceID(url))
}

// AddSubscription adds a new subscription to the updater
func (u *Updater) AddSubscription(url string) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	id := domain.SourceID(url)
	// Check if already exists
	if _, exists := u.states[id]; exists {
		return nil
	}

	// Add to state
	u.states[id] = SubscriptionState{
		Source:     id,
		LastUpdate: time.Now().UTC(),
	}

	// Save state
	return u.saveStateLocked()
}

// RemoveSubscription removes a subscription from the updater
func (u *Updater) RemoveSubscription(url string) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	delete(u.states, domain.SourceID(url))

	// Save state
	return u.saveStateLocked()
}
