// Package purge removes values that are not configs (http(s) web pages,
// subscription-panel links with a personal token, bare host:port URLs)
// from saved state and from generated files, so a restore of older
// published files can never bring them back. It only ever reports counts.
package purge

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/health"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

// Counts are what a purge removed; never the values themselves.
type Counts struct {
	ConfigsDropped    int
	CandidatesDropped int
	QualityDropped    int
	HealthRedacted    int
	OriginsHashed     int
	FilesScanned      int
	FilesChanged      int
	EntriesRemoved    int
}

// Add sums two counts.
func (c Counts) Add(other Counts) Counts {
	c.ConfigsDropped += other.ConfigsDropped
	c.CandidatesDropped += other.CandidatesDropped
	c.QualityDropped += other.QualityDropped
	c.HealthRedacted += other.HealthRedacted
	c.OriginsHashed += other.OriginsHashed
	c.FilesScanned += other.FilesScanned
	c.FilesChanged += other.FilesChanged
	c.EntriesRemoved += other.EntriesRemoved
	return c
}

// GeneratedDirs are the folders (relative to the project root) whose text
// files are cleaned: generated outputs, the archive and both report folders.
var GeneratedDirs = []string{"output", "archive", "reports", filepath.Join("data", "reports")}

// Run cleans the state under root/data/state and the generated files under
// GeneratedDirs. Missing files and folders are skipped.
func Run(root string) (Counts, error) {
	counts, err := State(filepath.Join(root, "data", "state"))
	if err != nil {
		return counts, err
	}
	dirs := make([]string, 0, len(GeneratedDirs))
	for _, dir := range GeneratedDirs {
		dirs = append(dirs, filepath.Join(root, dir))
	}
	files, err := Files(dirs)
	return counts.Add(files), err
}

// State drops non-config values from configs.json, subscription-link
// candidates from candidates.json, non-config records from quality.json,
// and redacts source URLs from the saved errors in health.json. A file is
// rewritten only when something changed; a missing file is skipped.
func State(stateDir string) (Counts, error) {
	var counts Counts
	if path := filepath.Join(stateDir, "configs.json"); exists(path) {
		store, err := state.Open(path)
		if err != nil {
			return counts, err
		}
		if counts.ConfigsDropped = store.DropNonConfigs(); counts.ConfigsDropped > 0 {
			if err := store.Save(); err != nil {
				return counts, err
			}
		}
	}
	if path := filepath.Join(stateDir, "candidates.json"); exists(path) {
		store, err := state.OpenCandidates(path)
		if err != nil {
			return counts, err
		}
		counts.CandidatesDropped = store.DropSubscriptionTokens()
		counts.OriginsHashed = store.HashSourceOrigins()
		if counts.CandidatesDropped+counts.OriginsHashed > 0 {
			if err := store.Save(); err != nil {
				return counts, err
			}
		}
	}
	if path := filepath.Join(stateDir, "quality.json"); exists(path) {
		store, err := quality.OpenStore(path)
		if err != nil {
			return counts, err
		}
		if counts.QualityDropped = store.DropNonConfigs(); counts.QualityDropped > 0 {
			if err := store.Save(); err != nil {
				return counts, err
			}
		}
	}
	if path := filepath.Join(stateDir, "health.json"); exists(path) {
		store, err := health.Open(path)
		if err != nil {
			return counts, err
		}
		if counts.HealthRedacted = store.RedactErrors(); counts.HealthRedacted > 0 {
			if err := store.Save(); err != nil {
				return counts, err
			}
		}
	}
	return counts, nil
}

var textExtensions = map[string]bool{".txt": true, ".md": true, ".csv": true, ".json": true, ".yaml": true, ".yml": true}

// Files cleans every text file under dirs (.txt, .md, .csv, .json, .yaml):
// config lists lose http(s) lines that are not configs, every file loses
// lines or entries carrying a third-party /sub/<token> link, and base64
// subscription files are decoded, cleaned and re-encoded in the same
// encoding. Missing folders are skipped.
func Files(dirs []string) (Counts, error) {
	var counts Counts
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return counts, err
		}
		if !info.IsDir() {
			continue
		}
		err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.Type().IsRegular() || !textExtensions[strings.ToLower(filepath.Ext(path))] {
				return nil
			}
			counts.FilesScanned++
			removed, err := File(path)
			if err != nil {
				return err
			}
			if removed > 0 {
				counts.FilesChanged++
				counts.EntriesRemoved += removed
			}
			return nil
		})
		if err != nil {
			return counts, err
		}
	}
	return counts, nil
}

// File cleans one file in place and returns how many lines or entries it
// removed. The file is rewritten only when something was removed.
func File(path string) (int, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	original := string(content)
	var cleaned string
	var removed int
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		cleaned, removed, err = cleanJSON(original)
		if err != nil {
			// Not valid JSON: fall back to line filtering.
			cleaned, removed = cleanLines(original, false)
		}
	case ".txt":
		if decoded, encoding, ok := decodeSubscription(original); ok {
			text, n := cleanLines(decoded, true)
			if n > 0 {
				cleaned, removed = encoding.EncodeToString([]byte(text)), n
				if strings.HasSuffix(original, "\n") {
					cleaned += "\n"
				}
			}
		} else {
			cleaned, removed = cleanLines(original, true)
		}
	default:
		cleaned, removed = cleanLines(original, false)
	}
	if removed == 0 {
		return 0, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return removed, os.WriteFile(path, []byte(cleaned), info.Mode().Perm())
}

// cleanLines drops lines carrying a third-party subscription link and, in
// config lists, lines that are http(s) links but not configs.
func cleanLines(text string, configList bool) (string, int) {
	lines := strings.Split(text, "\n")
	kept := lines[:0]
	removed := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if domain.ContainsSubscriptionToken(line) || (configList && trimmed != "" && domain.IsNonConfigValue(trimmed)) {
			removed++
			continue
		}
		kept = append(kept, line)
	}
	if removed == 0 {
		return text, 0
	}
	return strings.Join(kept, "\n"), removed
}

var subscriptionEncodings = []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding}

// decodeSubscription recognizes a base64 subscription file (one blob, no
// plain share links) and returns its text and the encoding it used.
func decodeSubscription(text string) (string, *base64.Encoding, bool) {
	if strings.Contains(text, "://") {
		return "", nil, false
	}
	compact := strings.Join(strings.Fields(text), "")
	if len(compact) < 8 {
		return "", nil, false
	}
	for _, encoding := range subscriptionEncodings {
		decoded, err := encoding.DecodeString(compact)
		if err == nil && strings.Contains(string(decoded), "://") {
			return string(decoded), encoding, true
		}
	}
	return "", nil, false
}

// configKeys are JSON fields that hold a config link.
var configKeys = map[string]bool{"link": true, "value": true, "config": true, "uri": true}

// cleanJSON removes array entries that hold a non-config link (in a config
// field, or a third-party subscription link anywhere in the entry) and
// blanks such links in other fields. The file keeps its indentation style.
func cleanJSON(text string) (string, int, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", 0, err
	}
	cleaned, removed := cleanValue(value, "")
	if removed == 0 {
		return text, 0, nil
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if strings.Contains(strings.TrimSpace(text), "\n") {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(cleaned); err != nil {
		return "", 0, err
	}
	out := buffer.String()
	if !strings.HasSuffix(text, "\n") {
		out = strings.TrimSuffix(out, "\n")
	}
	return out, removed, nil
}

func cleanValue(value any, key string) (any, int) {
	switch typed := value.(type) {
	case []any:
		kept := make([]any, 0, len(typed))
		removed := 0
		for _, item := range typed {
			if badEntry(item, key) {
				removed++
				continue
			}
			item, n := cleanValue(item, key)
			removed += n
			kept = append(kept, item)
		}
		return kept, removed
	case map[string]any:
		removed := 0
		for field, item := range typed {
			if text, ok := item.(string); ok {
				if domain.ContainsSubscriptionToken(text) || (configKeys[strings.ToLower(field)] && domain.IsNonConfigValue(text)) {
					typed[field] = ""
					removed++
				}
				continue
			}
			cleaned, n := cleanValue(item, field)
			typed[field] = cleaned
			removed += n
		}
		return typed, removed
	}
	return value, 0
}

// badEntry reports whether an array entry must go: a string that is a
// non-config link (in a config list) or a subscription link, or an object
// whose config field or any text carries one.
func badEntry(item any, key string) bool {
	switch typed := item.(type) {
	case string:
		return domain.ContainsSubscriptionToken(typed) || (configKeys[strings.ToLower(key)] && domain.IsNonConfigValue(typed))
	case map[string]any:
		for field, value := range typed {
			if text, ok := value.(string); ok && configKeys[strings.ToLower(field)] && domain.IsNonConfigValue(text) {
				return true
			}
		}
		return containsToken(typed)
	}
	return false
}

func containsToken(value any) bool {
	switch typed := value.(type) {
	case string:
		return domain.ContainsSubscriptionToken(typed)
	case []any:
		for _, item := range typed {
			if containsToken(item) {
				return true
			}
		}
	case map[string]any:
		for _, item := range typed {
			if containsToken(item) {
				return true
			}
		}
	}
	return false
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
