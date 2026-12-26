package repository

import (
	"encoding/csv"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func LoadChannels(path string) ([]domain.Channel, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open channels file: %w", err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read channels CSV: %w", err)
	}

	seen := make(map[string]bool)
	channels := make([]domain.Channel, 0, len(rows))
	for index, row := range rows {
		if len(row) == 0 || (index == 0 && strings.EqualFold(strings.TrimSpace(row[0]), "url")) {
			continue
		}

		// Extract the first column (URL or name)
		rawURL := strings.TrimSpace(row[0])

		// Try to extract channel name from URL or use as-is
		name := NormalizeTelegramChannel(rawURL)

		// If normalization failed, try to extract from URL format
		if name == "" {
			// Try to parse as URL
			if strings.Contains(rawURL, "t.me") || strings.Contains(rawURL, "telegram.me") {
				// Extract path from URL
				parsed, err := url.Parse(rawURL)
				if err == nil && parsed.Path != "" {
					// Remove leading slash and "s/" if present
					path := strings.TrimPrefix(parsed.Path, "/s/")
					path = strings.TrimPrefix(path, "/")
					name = NormalizeTelegramChannel(path)
				}
			}
		}

		if name == "" || seen[name] {
			continue
		}
		enabled := true
		if len(row) > 1 && strings.EqualFold(strings.TrimSpace(row[1]), "false") {
			enabled = false
		}
		note := ""
		if len(row) > 2 {
			note = strings.TrimSpace(row[2])
		}
		seen[name] = true
		channels = append(channels, domain.Channel{
			URL: "https://t.me/s/" + name, Name: name, Enabled: enabled, Note: note,
		})
	}
	return channels, nil
}

func NormalizeTelegramChannel(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.TrimPrefix(value, "@")

	// Remove various Telegram URL prefixes
	prefixes := []string{
		"https://t.me/s/",
		"http://t.me/s/",
		"https://t.me/",
		"http://t.me/",
		"t.me/s/",
		"t.me/",
	}

	for _, prefix := range prefixes {
		value = strings.TrimPrefix(value, prefix)
	}

	// Remove trailing characters
	value = strings.Trim(value, "/ .,;:!?#")

	// Validate the channel name
	if value == "" || strings.ContainsAny(value, "?#/ ") {
		return ""
	}

	// Check if all characters are valid for Telegram channel names
	for _, r := range value {
		if !(unicode.IsLower(r) || unicode.IsDigit(r) || r == '_') {
			return ""
		}
	}

	return value
}

func AddChannel(path string, name string) error {
	channels, err := LoadChannels(path)
	if err != nil {
		return err
	}
	for _, channel := range channels {
		if channel.Name == name {
			return nil
		}
	}
	channels = append(channels, domain.Channel{URL: "https://t.me/s/" + name, Name: name, Enabled: true, Note: "auto-discovered"})
	return writeChannels(path, channels)
}

// AutoDisabledNote prefixes the note of channels disabled by the quality
// policy, so they can be re-enabled with the reenable-channels command.
const AutoDisabledNote = "auto-disabled:low-quality"

// DisableChannels sets enabled=false for the named channels and tags their
// note. It returns the names that were actually changed.
func DisableChannels(path string, names []string, reason string) ([]string, error) {
	channels, err := LoadChannels(path)
	if err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, name := range names {
		wanted[name] = true
	}
	var changed []string
	for index, channel := range channels {
		if !wanted[channel.Name] || !channel.Enabled {
			continue
		}
		channels[index].Enabled = false
		note := AutoDisabledNote + " " + reason
		if channel.Note != "" {
			note += " (was: " + channel.Note + ")"
		}
		channels[index].Note = note
		changed = append(changed, channel.Name)
	}
	if len(changed) == 0 {
		return nil, nil
	}
	return changed, writeChannels(path, channels)
}

// ReenableAutoDisabled turns every channel disabled by the quality policy
// back on and restores its previous note.
func ReenableAutoDisabled(path string) ([]string, error) {
	channels, err := LoadChannels(path)
	if err != nil {
		return nil, err
	}
	var changed []string
	for index, channel := range channels {
		if channel.Enabled || !strings.HasPrefix(channel.Note, AutoDisabledNote) {
			continue
		}
		channels[index].Enabled = true
		note := ""
		if start := strings.Index(channel.Note, "(was: "); start >= 0 && strings.HasSuffix(channel.Note, ")") {
			note = channel.Note[start+len("(was: ") : len(channel.Note)-1]
		}
		channels[index].Note = note
		changed = append(changed, channel.Name)
	}
	if len(changed) == 0 {
		return nil, nil
	}
	return changed, writeChannels(path, channels)
}

func writeChannels(path string, channels []domain.Channel) error {
	rows := [][]string{{"url", "enabled", "note"}}
	for _, channel := range channels {
		rows = append(rows, []string{channel.URL, strconv.FormatBool(channel.Enabled), channel.Note})
	}
	temporary := path + ".next"
	file, err := os.Create(temporary)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(file)
	err = writer.WriteAll(rows)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(temporary)
		return err
	}
	return os.Rename(temporary, path)
}
