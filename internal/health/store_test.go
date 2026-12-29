package health

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestUnknownFailureDoesNotBecomeInactive(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "health.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC)
	store.UpdateChannel("example", StatusUnknown, "timeout", now)
	record, ok := store.Channel("example")
	if !ok || record.Status != StatusUnknown || record.ConsecutiveFailures != 1 {
		t.Fatalf("unexpected record: %#v", record)
	}
	store.UpdateChannel("example", StatusActive, "", now.Add(time.Minute))
	record, _ = store.Channel("example")
	if record.Status != StatusActive || record.ConsecutiveFailures != 0 {
		t.Fatalf("active state did not reset: %#v", record)
	}
}

const fakeSourceURL = "https://panel.example.com:2096/sub/FAKEtoken0123456789abcdefFAKE"

func TestSourceRecordsAreKeyedBySourceID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "health.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	store.UpdateSource(fakeSourceURL, StatusNotFound, "GET "+fakeSourceURL+": HTTP 404", now)
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "FAKEtoken") || strings.Contains(string(content), "panel.example.com") {
		t.Fatal("health.json holds the source URL")
	}
	id := domain.SourceID(fakeSourceURL)
	if !strings.Contains(string(content), `"`+id+`"`) {
		t.Fatalf("health.json does not key the source by %s", id)
	}
	if !strings.Contains(string(content), "GET "+id+": HTTP 404") {
		t.Fatal("saved error is not redacted to the source ID")
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	record, ok := reopened.Source(fakeSourceURL)
	if !ok || record.Status != StatusNotFound || record.ConsecutiveFailures != 1 {
		t.Fatalf("source record after reopen = %#v, %v", record, ok)
	}
	if record.LastError != "GET "+id+": HTTP 404" || !record.LastCheckedAt.Equal(now) {
		t.Fatalf("source record fields = %#v", record)
	}
	if byID, ok := reopened.Source(id); !ok || byID.Status != record.Status {
		t.Fatalf("lookup by source ID = %#v, %v", byID, ok)
	}
}

func TestOpenMigratesLegacyURLKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "health.json")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	legacy, err := json.Marshal(map[string]interface{}{
		"channels": map[string]Record{},
		"sources": map[string]Record{
			fakeSourceURL: {Status: StatusNotFound, LastCheckedAt: now, ConsecutiveFailures: 3, LastError: "GET " + fakeSourceURL + ": HTTP 404"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}

	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id := domain.SourceID(fakeSourceURL)
	if _, exists := store.Data().Sources[fakeSourceURL]; exists {
		t.Fatal("legacy URL key survived Open")
	}
	record, ok := store.Source(fakeSourceURL)
	if !ok || record.ConsecutiveFailures != 3 || record.LastError != "GET "+id+": HTTP 404" {
		t.Fatalf("migrated record = %#v, %v", record, ok)
	}
	if n := store.RedactErrors(); n != 1 {
		t.Fatalf("RedactErrors after migration = %d, want 1", n)
	}
	if n := store.RedactErrors(); n != 0 {
		t.Fatalf("second RedactErrors = %d, want 0", n)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "FAKEtoken") || strings.Contains(string(content), "panel.example.com") {
		t.Fatal("saved health.json still holds the source URL")
	}
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := again.RedactErrors(); n != 0 {
		t.Fatalf("RedactErrors after the rewrite = %d, want 0", n)
	}
}

func TestMigrateKeepsNewerRecordAlreadyUnderID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "health.json")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	id := domain.SourceID(fakeSourceURL)
	legacy, err := json.Marshal(map[string]interface{}{
		"channels": map[string]Record{},
		"sources": map[string]Record{
			fakeSourceURL: {Status: StatusActive, LastCheckedAt: now.Add(-time.Hour)},
			id:            {Status: StatusNotFound, LastCheckedAt: now, ConsecutiveFailures: 2, LastError: "GET " + id + ": HTTP 404"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	record, ok := store.Source(fakeSourceURL)
	if !ok || record.Status != StatusNotFound || !record.LastCheckedAt.Equal(now) {
		t.Fatalf("newer record under the ID was replaced: %#v, %v", record, ok)
	}
	if len(store.Data().Sources) != 1 {
		t.Fatalf("sources after merge = %d, want 1", len(store.Data().Sources))
	}
}
