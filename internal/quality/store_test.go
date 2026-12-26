package quality

import (
	"path/filepath"
	"testing"
	"time"
)

func TestRecordHistoryAndRemoval(t *testing.T) {
	record := &Record{}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		record.AddResult(Result{At: base.Add(time.Duration(i) * time.Minute).Unix(), OK: true, Millis: 100 + i}, 3, 2)
	}
	if len(record.History) != 3 || record.History[0].Millis != 102 {
		t.Fatalf("history must keep the last 3 results: %+v", record.History)
	}
	record.AddResult(Result{At: base.Add(time.Hour).Unix()}, 3, 2)
	if !record.RemovedAt.IsZero() {
		t.Fatal("one failure must not remove")
	}
	record.AddResult(Result{At: base.Add(2 * time.Hour).Unix()}, 3, 2)
	if record.RemovedAt.IsZero() || record.ConsecutiveFailures != 2 {
		t.Fatalf("two consecutive failures must remove: %+v", record)
	}
	if record.Working(base.Add(2*time.Hour), time.Hour) {
		t.Fatal("removed config cannot be working")
	}
	record.AddResult(Result{At: base.Add(3 * time.Hour).Unix(), OK: true, Millis: 50}, 3, 2)
	if !record.RemovedAt.IsZero() || record.ConsecutiveFailures != 0 {
		t.Fatal("a success restores the config")
	}
	if !record.Working(base.Add(3*time.Hour), time.Hour) || record.Working(base.Add(5*time.Hour), time.Hour) {
		t.Fatal("working depends on the age of the last success")
	}
}

func TestScorePrefersReliableFastFresh(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	at := now.Unix()
	reliable := &Record{History: []Result{{At: at, OK: true, Millis: 150}, {At: at, OK: true, Millis: 160}}}
	flaky := &Record{History: []Result{{At: at, OK: false}, {At: at, OK: true, Millis: 150}}}
	slow := &Record{History: []Result{{At: at, OK: true, Millis: 2500}, {At: at, OK: true, Millis: 2600}}}
	stale := &Record{History: []Result{{At: now.Add(-20 * time.Hour).Unix(), OK: true, Millis: 150}, {At: now.Add(-20 * time.Hour).Unix(), OK: true, Millis: 150}}}
	if !(reliable.Score(now) > flaky.Score(now) && reliable.Score(now) > slow.Score(now) && reliable.Score(now) > stale.Score(now)) {
		t.Fatalf("unexpected scores: reliable=%v flaky=%v slow=%v stale=%v", reliable.Score(now), flaky.Score(now), slow.Score(now), stale.Score(now))
	}
	if (&Record{}).Score(now) != 0 {
		t.Fatal("untested config scores 0")
	}
}

func TestStorePersistsAndPrunes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "quality.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	store.Data.Records["old"] = &Record{Value: "a", LastSeen: now.AddDate(0, 0, -9)}
	store.Data.Records["new"] = &Record{Value: "b", LastSeen: now, History: []Result{{At: now.Unix(), OK: true, Millis: 10}}}
	if removed := store.Prune(now.AddDate(0, 0, -7)); removed != 1 {
		t.Fatalf("expected 1 pruned, got %d", removed)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.Data.Records) != 1 || reopened.Data.Records["new"].History[0].Millis != 10 {
		t.Fatalf("unexpected reopened data: %+v", reopened.Data.Records)
	}
}
