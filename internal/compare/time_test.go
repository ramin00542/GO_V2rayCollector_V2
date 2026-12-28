package compare

import (
	"testing"
	"time"
)

// Bug 2: names were split on "_" so the "20060102_150405" layout never
// matched a single piece and the time of day was lost.
func TestExtractTimeFromFilenameKeepsTheTime(t *testing.T) {
	cases := map[string]time.Time{
		"config_test_20240101_120000.json": time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		"config_test_20261228_000001.json": time.Date(2026, 12, 28, 0, 0, 1, 0, time.UTC),
		"config_test_20261228_235959.json": time.Date(2026, 12, 28, 23, 59, 59, 0, time.UTC),
		"20250615_083015.json":             time.Date(2025, 6, 15, 8, 30, 15, 0, time.UTC),
		"report_20250615_083015_v2.json":   time.Date(2025, 6, 15, 8, 30, 15, 0, time.UTC),
		"config_test_20240101.json":        time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	for name, want := range cases {
		if got := extractTimeFromFilename(name); !got.Equal(want) {
			t.Errorf("%s: got %v; want %v", name, got, want)
		}
	}
}

func TestExtractTimeFromFilenameInvalidFallsBack(t *testing.T) {
	// An impossible time keeps the valid date.
	if got := extractTimeFromFilename("config_test_20240101_256199.json"); !got.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("invalid time: got %v; want the date only", got)
	}
	// No timestamp at all: current time, as before.
	before := time.Now().UTC().Add(-time.Second)
	for _, name := range []string{"config_test_latest.json", "config_test_20241301_120000.json", "notes.json", ""} {
		got := extractTimeFromFilename(name)
		if got.Before(before) || got.After(time.Now().UTC().Add(time.Second)) {
			t.Errorf("%q: got %v; want about now", name, got)
		}
	}
}
