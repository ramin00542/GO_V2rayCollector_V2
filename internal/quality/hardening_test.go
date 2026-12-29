package quality

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/clientfmt"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// rankedPool builds n ranked items named p0..pn; names in broken are
// rejected by the fake validator, names in unconvertible cannot be
// expressed in the client format.
func rankedPool(n int) []Ranked {
	pool := make([]Ranked, 0, n)
	for i := 0; i < n; i++ {
		pool = append(pool, Ranked{Key: fmt.Sprintf("k%d", i), Country: "US", Latency: 100 + i})
	}
	return pool
}

func nameProxy(item Ranked) clientfmt.Proxy {
	return clientfmt.Proxy{Name: strings.Replace(item.Key, "k", "p", 1)}
}

func joinRender(items []clientfmt.Proxy) ([]byte, int) {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Name)
	}
	return []byte(strings.Join(names, ",")), len(items)
}

func TestBuildProfileBackfillsConversionAndValidationDrops(t *testing.T) {
	pool := rankedPool(10)
	unconvertible := map[string]bool{"p1": true, "p4": true}
	convertible := func(proxy clientfmt.Proxy) bool { return !unconvertible[proxy.Name] }
	// The fake client rejects p2 and p7.
	check := func(content []byte, _ time.Duration) error {
		for _, name := range strings.Split(string(content), ",") {
			if name == "p2" || name == "p7" {
				return fmt.Errorf("broken %s", name)
			}
		}
		return nil
	}
	content, count, rejected := buildProfile(pool, 5, nameProxy, convertible, joinRender, check, time.Time{})
	if count != 5 {
		t.Fatalf("count = %d, want the profile backfilled to 5 (%s)", count, content)
	}
	for _, gone := range []string{"p1", "p2", "p4"} {
		if strings.Contains(string(content), gone) {
			t.Fatalf("rejected proxy %s in profile %s", gone, content)
		}
	}
	if rejected < 3 {
		t.Fatalf("rejected = %d, want at least the 3 known drops", rejected)
	}
}

func TestBuildProfileWithoutValidatorStillBackfills(t *testing.T) {
	pool := rankedPool(8)
	convertible := func(proxy clientfmt.Proxy) bool { return proxy.Name != "p0" && proxy.Name != "p1" }
	_, count, rejected := buildProfile(pool, 4, nameProxy, convertible, joinRender, nil, time.Time{})
	if count != 4 || rejected != 2 {
		t.Fatalf("count = %d rejected = %d, want 4 and 2", count, rejected)
	}
}

func TestProfilePoolTopFirstThenRest(t *testing.T) {
	top := []Ranked{{Key: "b"}, {Key: "a"}}
	rest := []Ranked{{Key: "a"}, {Key: "b"}, {Key: "c"}, {Key: "d"}}
	pool := profilePool(top, rest, 3)
	keys := make([]string, 0, len(pool))
	for _, item := range pool {
		keys = append(keys, item.Key)
	}
	if strings.Join(keys, ",") != "b,a,c" {
		t.Fatalf("pool = %v, want top first, deduped, capped", keys)
	}
}

func TestValidatedSelectionSpentDeadlinePublishesAsRendered(t *testing.T) {
	proxies := []clientfmt.Proxy{{Name: "p0"}, {Name: "p1"}}
	called := false
	check := func(content []byte, _ time.Duration) error {
		called = true
		return fmt.Errorf("always broken")
	}
	content, count, dropped, kept := validatedSelection(proxies, joinRender, check, time.Now().Add(-time.Second))
	if called {
		t.Fatal("checker must not run after the validation deadline")
	}
	if count != 2 || dropped != 0 || len(kept) != 2 || string(content) != "p0,p1" {
		t.Fatalf("spent deadline must publish as rendered: %s count=%d dropped=%d", content, count, dropped)
	}
}

type panicProber struct{}

func (panicProber) Probe(ctx context.Context, value string, info linkinfo.Info) Outcome {
	panic("malformed config")
}

func TestRunTestsSurvivesProbePanicNilRecordAndZeroWorkers(t *testing.T) {
	store := &Store{Data: Data{Records: map[string]*Record{
		"a": {Value: "vless://x", Protocol: domain.ProtocolVLESS},
	}}}
	settings := domain.QualitySettings{Tester: domain.TesterSettings{BudgetSeconds: 5}}
	stats := RunTests(context.Background(), store, map[string]linkinfo.Info{}, []string{"a", "missing"}, panicProber{}, settings, time.Now)
	if stats.Tested != 1 || stats.Skipped != 1 {
		t.Fatalf("stats = %+v, want one tested (panic recorded) and one skipped (nil record)", stats)
	}
	if last, ok := store.Data.Records["a"].Last(); !ok || last.OK {
		t.Fatalf("panic must be recorded as a failed test: %+v", last)
	}
}

func TestDNSBLIncompleteCheckKeepsPreviousListings(t *testing.T) {
	store := &IntelStore{Data: IntelData{IPs: map[string]*IPInfo{
		"192.0.2.1": {Listed: []string{"bl.example"}, DNSBLComplete: true},
	}, Hosts: map[string]*HostEntry{}}}
	checker := &DNSBLChecker{
		Zones:   []string{"bl.example"},
		Timeout: time.Second,
		Lookup: func(ctx context.Context, host string) ([]string, error) {
			return nil, fmt.Errorf("resolver down")
		},
	}
	// The cached answer is stale (zero checked-at), so a recheck runs
	// and fails: the known listing must survive.
	checker.CheckAll(context.Background(), store, []string{"192.0.2.1"}, checker.Zones, time.Hour, time.Now(), 10)
	info := store.Data.IPs["192.0.2.1"]
	if len(info.Listed) != 1 || info.Listed[0] != "bl.example" {
		t.Fatalf("incomplete check erased listings: %+v", info)
	}
	if info.DNSBLComplete {
		t.Fatal("failed check must not be marked complete")
	}
}

func TestIntelPruneToleratesNilEntries(t *testing.T) {
	store := &IntelStore{Data: IntelData{
		IPs:   map[string]*IPInfo{"192.0.2.1": nil},
		Hosts: map[string]*HostEntry{"x.example": nil},
	}}
	store.Prune(time.Now(), time.Hour) // must not panic
	if len(store.Data.IPs) != 0 || len(store.Data.Hosts) != 0 {
		t.Fatalf("nil entries must be pruned: %+v", store.Data)
	}
}
