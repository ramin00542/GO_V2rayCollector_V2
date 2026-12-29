package output

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

func snapshotEntries(now time.Time, link string) []state.Entry {
	return []state.Entry{{
		Value:       link,
		Protocol:    domain.ProtocolVLESS,
		Fingerprint: "fp-" + link,
		Observations: map[string]state.Observation{
			"s": {Kind: domain.SourceSubscription, LastSeenAt: now},
		},
	}}
}

func TestPublishReplacesSnapshotAndCleansTemporaryDirs(t *testing.T) {
	root := filepath.Join(t.TempDir(), "output")
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	start, end := DayBounds(now)
	opts := SnapshotOptions{WriteProtocols: true, WriteCombined: true}

	first := "vless://id@first.example:443?security=tls#first"
	second := "vless://id@second.example:443?security=tls#second"
	if err := Publish(root, snapshotEntries(now, first), start, end, opts); err != nil {
		t.Fatalf("first publish: %v", err)
	}
	if err := Publish(root, snapshotEntries(now, second), start, end, opts); err != nil {
		t.Fatalf("second publish: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "subscription", "protocols", "vless.txt"))
	if err != nil || !strings.Contains(string(got), "second.example") || strings.Contains(string(got), "first.example") {
		t.Fatalf("snapshot content = %q, %v", got, err)
	}
	for _, leftover := range []string{root + ".next", root + ".prev"} {
		if _, err := os.Stat(leftover); !os.IsNotExist(err) {
			t.Fatalf("temporary directory %s left behind", leftover)
		}
	}
}

// TestPublishRestoresPreviousSnapshotWhenActivationFails simulates a failure
// while swapping the freshly written tree into place: the old snapshot must
// still be there (the old RemoveAll-first code lost it at this point).
func TestPublishRestoresPreviousSnapshotWhenActivationFails(t *testing.T) {
	root := filepath.Join(t.TempDir(), "output")
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	start, end := DayBounds(now)
	opts := SnapshotOptions{WriteProtocols: true}

	first := "vless://id@old.example:443?security=tls#old"
	second := "vless://id@new.example:443?security=tls#new"
	if err := Publish(root, snapshotEntries(now, first), start, end, opts); err != nil {
		t.Fatalf("seed publish: %v", err)
	}

	orig := renamePath
	defer func() { renamePath = orig }()
	renamePath = func(from, to string) error {
		if strings.HasSuffix(from, ".next") {
			return errors.New("simulated rename failure")
		}
		return orig(from, to)
	}

	if err := Publish(root, snapshotEntries(now, second), start, end, opts); err == nil {
		t.Fatal("publish should report the failed swap")
	}
	renamePath = orig

	got, err := os.ReadFile(filepath.Join(root, "subscription", "protocols", "vless.txt"))
	if err != nil {
		t.Fatalf("previous snapshot is gone after a failed publish: %v", err)
	}
	if !strings.Contains(string(got), "old.example") {
		t.Fatalf("previous snapshot content = %q, want the old link", got)
	}
	if _, err := os.Stat(root + ".prev"); !os.IsNotExist(err) {
		t.Fatal("backup directory was not cleaned up after rollback")
	}
	if _, err := os.Stat(root + ".next"); !os.IsNotExist(err) {
		t.Fatal("failed candidate directory was not cleaned up")
	}
}
