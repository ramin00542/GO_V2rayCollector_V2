package quality

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

func realityRanked(key, ip string, score float64, latency int) Ranked {
	return Ranked{
		Key: key, Value: key, Working: true, Score: score, Latency: latency, IP: ip,
		Protocol: domain.ProtocolVLESS,
		Info: linkinfo.Info{
			Protocol: domain.ProtocolVLESS, Server: ip, Port: 443, Network: "tcp",
			Security: "reality", SNI: "www.microsoft.com", UUID: "uuid-" + key,
		},
	}
}

func bareSSRanked(key, ip string, score float64, latency int) Ranked {
	return Ranked{
		Key: key, Value: key, Working: true, Score: score, Latency: latency, IP: ip,
		Protocol: domain.ProtocolShadowsocks,
		Info: linkinfo.Info{
			Protocol: domain.ProtocolShadowsocks, Server: ip, Port: 19999,
			Network: "tcp", Security: "none", Method: "aes-256-gcm", Password: "farm-pass",
		},
		IPInfo: &IPInfo{AS: "AS64500 FarmHost", ISP: "FarmHost"},
	}
}

// A perfect measured score from the US must not beat a Reality config
// on 443: shape carries the majority of RankScore.
func TestRankScoreFavoursRealityOverBareFarm(t *testing.T) {
	farm := bareSSRanked("farm", "203.0.113.9", 1.0, 30)
	reality := realityRanked("reality", "198.51.100.9", 0.70, 220)
	cdn := Ranked{
		Key: "cdn", Working: true, Score: 0.70, Latency: 200, Protocol: domain.ProtocolVLESS,
		Info: linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "cdn.example.com", Port: 443, Network: "ws", Security: "tls", SNI: "cdn.example.com", UUID: "u-cdn"},
	}
	if RankScore(reality) <= RankScore(farm) {
		t.Fatalf("reality RankScore %v must beat bare ss farm %v", RankScore(reality), RankScore(farm))
	}
	if RankScore(cdn) <= RankScore(farm) {
		t.Fatalf("cdn RankScore %v must beat bare ss farm %v", RankScore(cdn), RankScore(farm))
	}
	// Same for the fast tier order inside its latency pool.
	if FastRankScore(reality) <= FastRankScore(farm) {
		t.Fatalf("fast: reality %v must beat farm %v", FastRankScore(reality), FastRankScore(farm))
	}
}

// One farm (same /24s, one port+provider, one shared password) cannot
// fill a curated list; later configs backfill the slots.
func TestDiverseTopCapsFarmAndBackfills(t *testing.T) {
	var ranked []Ranked
	for i := 0; i < 80; i++ {
		ranked = append(ranked, bareSSRanked(fmt.Sprintf("farm-%02d", i), fmt.Sprintf("203.0.%d.%d", i/10, i%10+1), 0.99, 40))
	}
	for i := 0; i < 60; i++ {
		ranked = append(ranked, realityRanked(fmt.Sprintf("reality-%02d", i), fmt.Sprintf("198.51.%d.%d", i, i+1), 0.80, 200))
	}
	top := diverseTop(ranked, 50)
	if len(top) != 50 {
		t.Fatalf("len = %d, want 50 (backfilled)", len(top))
	}
	farm := 0
	subnets := map[string]int{}
	for _, item := range top {
		if item.Protocol == domain.ProtocolShadowsocks {
			farm++
		}
		subnets[subnetKey(item)]++
	}
	// Port+provider and shared-credential caps are 3% of 50 = 2.
	if farm > 2 {
		t.Fatalf("farm entries = %d, want <= 2 in a 50 list", farm)
	}
	for subnet, n := range subnets {
		if n > subnetCap(50) {
			t.Fatalf("subnet %s has %d entries, cap %d", subnet, n, subnetCap(50))
		}
	}
	// A pool that is only the farm still fills the list (caps relax).
	onlyFarm := diverseTop(ranked[:80], 50)
	if len(onlyFarm) != 50 {
		t.Fatalf("farm-only pool len = %d, want 50", len(onlyFarm))
	}
}

// BalancedTop (best/light) applies the farm caps in the reserved and
// fill phases alike, while keeping the protocol balance.
func TestBalancedTopCapsFarm(t *testing.T) {
	var ranked []Ranked
	for i := 0; i < 60; i++ {
		ranked = append(ranked, bareSSRanked(fmt.Sprintf("farm-%02d", i), fmt.Sprintf("203.0.%d.%d", i/10, i%10+1), 0.99, 40))
	}
	for i := 0; i < 60; i++ {
		ranked = append(ranked, realityRanked(fmt.Sprintf("reality-%02d", i), fmt.Sprintf("198.51.%d.%d", i, i+1), 0.80, 200))
	}
	policy := domain.BalanceSettings{
		MinShare: map[string]float64{"vless": 0.25},
		MaxShare: map[string]float64{"ss": 0.4},
	}
	top := BalancedTop(ranked, 20, policy)
	if len(top) != 20 {
		t.Fatalf("len = %d, want 20", len(top))
	}
	if got := mix(top)["ss"]; got > 2 {
		t.Fatalf("ss farm entries = %d, want <= 2 (credential cap) in light-sized list", got)
	}
}

// FastTop: inside the latency pool a Reality config outranks the
// fastest farm entry, and the farm is capped.
func TestFastTopShapeAndFarmCap(t *testing.T) {
	var working []Ranked
	for i := 0; i < 30; i++ {
		working = append(working, bareSSRanked(fmt.Sprintf("farm-%02d", i), fmt.Sprintf("203.0.%d.%d", i/10, i%10+1), 0.95, 30+i))
	}
	for i := 0; i < 30; i++ {
		working = append(working, realityRanked(fmt.Sprintf("reality-%02d", i), fmt.Sprintf("198.51.%d.%d", i, i+1), 0.85, 180+i))
	}
	top, eligible := FastTop(working, 20)
	if eligible != 60 || len(top) != 20 {
		t.Fatalf("eligible=%d len=%d, want 60/20", eligible, len(top))
	}
	if top[0].Protocol != domain.ProtocolVLESS {
		t.Fatalf("fast top[0] = %s (%s), want a reality vless", top[0].Key, top[0].Protocol)
	}
	if got := mix(top)["ss"]; got > 2 {
		t.Fatalf("fast ss farm entries = %d, want <= 2", got)
	}
}

// Score no longer saturates at 1 for fresh, once-tested, fast configs:
// sample size and sub-100ms latency both distinguish.
func TestScoreDoesNotSaturate(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	at := now.Unix()
	once := &Record{History: []Result{{At: at, OK: true, Millis: 40}}}
	proven := &Record{History: []Result{
		{At: at, OK: true, Millis: 40}, {At: at, OK: true, Millis: 42},
		{At: at, OK: true, Millis: 38}, {At: at, OK: true, Millis: 41},
		{At: at, OK: true, Millis: 39}, {At: at, OK: true, Millis: 40},
	}}
	faster := &Record{History: []Result{{At: at, OK: true, Millis: 20}}}
	slower := &Record{History: []Result{{At: at, OK: true, Millis: 95}}}
	if once.Score(now) >= 1 || proven.Score(now) >= 1 {
		t.Fatalf("scores must stay below 1: once=%v proven=%v", once.Score(now), proven.Score(now))
	}
	if proven.Score(now) <= once.Score(now) {
		t.Fatalf("proven history %v must beat one lucky test %v", proven.Score(now), once.Score(now))
	}
	if faster.Score(now) <= slower.Score(now) {
		t.Fatalf("20ms %v must beat 95ms %v", faster.Score(now), slower.Score(now))
	}
}

// Fresh test selection: a Reality config from a proven channel is
// tested before bulk bare-Shadowsocks aggregator entries, and farm
// duplicates are deferred behind distinct configs.
func TestSelectForTestingPrioritisesShapeAndChannel(t *testing.T) {
	now := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	store := &Store{Data: Data{Records: map[string]*Record{}}}
	// Proven channel history.
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("proven-%d", i)
		store.Data.Records[key] = &Record{
			Protocol: domain.ProtocolVLESS, Channels: []string{"goodchan"},
			History:  []Result{{At: now.Add(-time.Hour).Unix(), OK: true, Millis: 150}},
			LastSeen: now,
		}
	}
	var keys []string
	for i := 0; i < 30; i++ {
		key := fmt.Sprintf("farm-%02d", i)
		store.Data.Records[key] = &Record{
			Protocol: domain.ProtocolShadowsocks, LastSeen: now,
			Value: fmt.Sprintf("ss://YWVzLTI1Ni1nY206ZmFybS1wYXNz@203.0.%d.%d:19999#x", i/10, i%10+1),
		}
		keys = append(keys, key)
	}
	store.Data.Records["reality-fresh"] = &Record{
		Protocol: domain.ProtocolVLESS, Channels: []string{"goodchan"}, LastSeen: now.Add(-2 * time.Hour),
		Value: "vless://11111111-2222-3333-4444-555555555555@198.51.100.7:443?security=reality&sni=www.microsoft.com&pbk=K#x",
	}
	keys = append(keys, "reality-fresh")
	settings := domain.QualitySettings{Tester: domain.TesterSettings{MaxTestsPerRun: 10, Concurrency: 2, BudgetSeconds: 5}}.WithDefaults()
	order := SelectForTesting(store, keys, now, settings)
	if len(order) != 10 {
		t.Fatalf("len = %d, want 10: %v", len(order), order)
	}
	found := false
	for _, key := range order {
		if key == "reality-fresh" {
			found = true
		}
	}
	if !found {
		t.Fatalf("reality config from proven channel must be tested in the capped run: %v", order)
	}
	farm := 0
	for _, key := range order {
		if strings.HasPrefix(key, "farm-") {
			farm++
		}
	}
	if farm >= 10 {
		t.Fatalf("farm must not take every slot: %v", order)
	}
}

// The report shows the best list's shape mix.
func TestReportShowsBestShape(t *testing.T) {
	summary := Summary{
		GeneratedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		Outputs: OutputStats{
			Best:           map[int]int{200: 200},
			BestByProtocol: map[int]map[string]int{200: {"vless": 150, "ss": 50}},
			BestShape:      map[int]ShapeStats{200: {Total: 200, Reality: 120, Port443: 160, RawIP: 90}},
		},
	}
	path := t.TempDir() + "/quality.md"
	if err := WriteReport(path, summary, nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(raw)
	want := "| best_200 shape | reality 120 (60%), port 443 160 (80%), raw IP 90 (45%) |"
	if !strings.Contains(content, want) {
		t.Fatalf("report lacks shape row %q:\n%s", want, content)
	}
}

// The reported bug: 17 of the 20 top-table rows were one farm —
// neighbouring IPs in a single /24 sharing one Shadowsocks password
// (and the rest one VLESS UUID). The table must be twenty different
// options: at most one row per /24 and per shared credential.
func TestTopTableTopIsTwentyDistinctOptions(t *testing.T) {
	var ranked []Ranked
	for i := 0; i < 17; i++ {
		ranked = append(ranked, bareSSRanked(fmt.Sprintf("farm-%02d", i), fmt.Sprintf("173.232.182.%d", i+1), 1.0, 60+i))
	}
	for i := 0; i < 40; i++ {
		item := realityRanked(fmt.Sprintf("reality-%02d", i), fmt.Sprintf("198.51.%d.%d", i, i+1), 0.9, 120+i)
		item.Country = []string{"DE", "NL", "FR", "GB", "CA", "CH", "FI", "SE"}[i%8]
		item.IPInfo = &IPInfo{AS: fmt.Sprintf("AS%d Provider%d", 64500+i, i)}
		switch i % 4 {
		case 1:
			item.Protocol = domain.ProtocolTrojan
			item.Info.Protocol = domain.ProtocolTrojan
			item.Info.Password = fmt.Sprintf("pass-%d", i)
			item.Info.UUID = ""
		case 2:
			item.Protocol = domain.ProtocolVMess
			item.Info.Protocol = domain.ProtocolVMess
		case 3:
			item.Protocol = domain.ProtocolHysteria2
			item.Info.Protocol = domain.ProtocolHysteria2
			item.Info.Password = fmt.Sprintf("pass-%d", i)
			item.Info.UUID = ""
		}
		ranked = append(ranked, item)
	}
	for i := range ranked[:17] {
		ranked[i].Country = "US"
	}
	top := topTableTop(ranked, 20)
	if len(top) != 20 {
		t.Fatalf("len = %d, want 20", len(top))
	}
	subnets, credentials, servers := map[string]int{}, map[string]int{}, map[string]int{}
	countries, protocols := map[string]int{}, map[string]int{}
	for _, item := range top {
		subnets[subnetKey(item)]++
		credentials[credentialKey(item)]++
		servers[item.Info.Server]++
		countries[item.Country]++
		protocols[string(item.Protocol)]++
	}
	for country, n := range countries {
		if n > 6 {
			t.Errorf("country %s has %d rows, cap 6", country, n)
		}
	}
	for protocol, n := range protocols {
		if n > 8 {
			t.Errorf("protocol %s has %d rows, cap 8", protocol, n)
		}
	}
	for name, counts := range map[string]map[string]int{"subnet": subnets, "credential": credentials, "server": servers} {
		for key, n := range counts {
			if key != "" && n > 1 {
				t.Errorf("%s %q appears %d times in the top table", name, key, n)
			}
		}
	}
}

// A pool smaller than the list must still not list one server twice.
func TestDiverseTopDropsSameServerDuplicates(t *testing.T) {
	const id = "b831381d-6324-4d53-ad4f-8cda48b30811"
	mk := func(sni string) Ranked {
		return Ranked{Key: sni, Value: "vless://" + id + "@203.0.113.10:443?security=reality&sni=" + sni + "&pbk=K#" + sni,
			Working: true, Score: 0.9, Protocol: domain.ProtocolVLESS,
			Info: linkinfo.Info{Protocol: domain.ProtocolVLESS, Server: "203.0.113.10", Port: 443, Security: "reality", SNI: sni, UUID: id}}
	}
	if got := diverseTop([]Ranked{mk("a.example.com"), mk("b.example.com")}, 20); len(got) != 1 {
		t.Fatalf("diverseTop kept %d rows of one server, want 1", len(got))
	}
	if got := BalancedTop([]Ranked{mk("a.example.com"), mk("b.example.com")}, 20, domain.BalanceSettings{}); len(got) != 1 {
		t.Fatalf("BalancedTop kept %d rows of one server, want 1", len(got))
	}
}
