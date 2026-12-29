package quality

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/xray"
)

const testUUID = "11111111-2222-3333-4444-555555555555"

func entry(value string, protocol domain.Protocol, seen time.Time, channel string) state.Entry {
	observations := map[string]state.Observation{"subscription:": {Kind: domain.SourceSubscription, LastSeenAt: seen}}
	if channel != "" {
		observations["telegram:"+channel] = state.Observation{Kind: domain.SourceTelegram, Channel: channel, LastSeenAt: seen}
	}
	return state.Entry{Value: value, Protocol: protocol, Fingerprint: value, LastSeenAt: seen, Observations: observations}
}

func TestDedupCollapsesRenamedCopies(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	entries := map[string]state.Entry{
		"a": entry("vless://"+testUUID+"@x.example.com:443?security=tls&sni=x.example.com#Channel%20A", domain.ProtocolVLESS, now.Add(-time.Hour), "https://t.me/s/chan_a"),
		"b": entry("vless://"+testUUID+"@x.example.com:443?sni=x.example.com&security=tls#Channel%20B", domain.ProtocolVLESS, now, "https://t.me/s/chan_b"),
		"c": entry("trojan://pw@y.example.com:443", domain.ProtocolTrojan, now.Add(-48*time.Hour), ""),
		"d": entry("tg://proxy?server=1.2.3.4&port=443&secret=abc", domain.ProtocolMTProto, now, ""),
	}
	candidates := Dedup(entries, now.Add(-24*time.Hour))
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate, got %+v", candidates)
	}
	got := candidates[0]
	if got.Value != entries["b"].Value {
		t.Fatalf("latest copy should win, got %s", got.Value)
	}
	if len(got.Channels) != 2 || got.Channels[0] != "chan_a" || got.Channels[1] != "chan_b" {
		t.Fatalf("channels must be merged and normalized: %v", got.Channels)
	}
}

func settingsForTest() domain.QualitySettings {
	return domain.QualitySettings{Tester: domain.TesterSettings{MaxTestsPerRun: 4, Concurrency: 2, BudgetSeconds: 5}}.WithDefaults()
}

func TestSelectForTestingOrder(t *testing.T) {
	now := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	store := &Store{Data: Data{Records: map[string]*Record{}}}
	add := func(key string, protocol domain.Protocol, history []Result, removed time.Time, seen time.Time) {
		store.Data.Records[key] = &Record{Protocol: protocol, History: history, RemovedAt: removed, LastSeen: seen}
	}
	old := now.Add(-48 * time.Hour).Unix()
	add("good-old", domain.ProtocolVLESS, []Result{{At: old, OK: true}}, time.Time{}, now)
	add("good-new", domain.ProtocolVLESS, []Result{{At: now.Unix() - 60, OK: true}}, time.Time{}, now)
	add("fresh-1", domain.ProtocolVMess, nil, time.Time{}, now.Add(-time.Hour))
	add("fresh-2", domain.ProtocolTrojan, nil, time.Time{}, now)
	add("failing", domain.ProtocolTrojan, []Result{{At: old}}, time.Time{}, now)
	add("removed-recent", domain.ProtocolTrojan, []Result{{At: now.Unix() - 60}}, now.Add(-time.Hour), now)
	add("hy2", domain.ProtocolHysteria2, nil, time.Time{}, now)
	keys := []string{"good-old", "good-new", "fresh-1", "fresh-2", "failing", "removed-recent", "hy2"}
	order := SelectForTesting(store, keys, now, settingsForTest())
	// fresh configs are interleaved by protocol: trojan, then vmess.
	want := []string{"good-old", "good-new", "fresh-2", "fresh-1"}
	if len(order) != len(want) {
		t.Fatalf("unexpected order %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("unexpected order %v, want %v", order, want)
		}
	}
}

type fakeProber struct {
	calls   int32
	results map[string]Outcome
	delay   time.Duration
}

func (f *fakeProber) Probe(ctx context.Context, value string, info linkinfo.Info) Outcome {
	atomic.AddInt32(&f.calls, 1)
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return Outcome{Err: ctx.Err().Error()}
		}
	}
	if outcome, ok := f.results[value]; ok {
		return outcome
	}
	return Outcome{Err: "unreachable", Engine: "fake"}
}

func TestRunTestsRecordsOutcomes(t *testing.T) {
	store := &Store{Data: Data{Records: map[string]*Record{
		"ok":   {Value: "ok"},
		"bad":  {Value: "bad"},
		"skip": {Value: "skip"},
	}}}
	prober := &fakeProber{results: map[string]Outcome{
		"ok":   {OK: true, Latency: 120 * time.Millisecond, Engine: "fake"},
		"skip": {Unsupported: "quic"},
	}}
	stats := RunTests(context.Background(), store, map[string]linkinfo.Info{}, []string{"ok", "bad", "skip"}, prober, settingsForTest(), time.Now)
	if stats.Tested != 2 || stats.Working != 1 || stats.Unsupported != 1 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if last, _ := store.Data.Records["ok"].Last(); !last.OK || last.Millis != 120 {
		t.Fatalf("unexpected ok record %+v", store.Data.Records["ok"])
	}
	if store.Data.Records["skip"].Unsupported == "" || len(store.Data.Records["skip"].History) != 0 {
		t.Fatal("unsupported configs are flagged, not failed")
	}
}

func TestRunTestsRespectsBudget(t *testing.T) {
	records := map[string]*Record{}
	order := []string{}
	for _, key := range []string{"a", "b", "c", "d", "e", "f"} {
		records[key] = &Record{Value: key}
		order = append(order, key)
	}
	store := &Store{Data: Data{Records: records}}
	settings := settingsForTest()
	settings.Tester.BudgetSeconds = 1
	settings.Tester.Concurrency = 1
	prober := &fakeProber{delay: 700 * time.Millisecond, results: map[string]Outcome{}}
	for _, key := range order {
		prober.results[key] = Outcome{OK: true, Latency: time.Millisecond, Engine: "fake"}
	}
	started := time.Now()
	stats := RunTests(context.Background(), store, map[string]linkinfo.Info{}, order, prober, settings, time.Now)
	if time.Since(started) > 3*time.Second {
		t.Fatal("budget was not enforced")
	}
	if stats.Skipped == 0 || stats.Tested+stats.Skipped != len(order) {
		t.Fatalf("unexpected budget stats %+v", stats)
	}
	for key, record := range records {
		if record.ConsecutiveFailures > 0 {
			t.Fatalf("budget expiry must not be recorded as a failure (%s)", key)
		}
	}
}

func TestAutoProberFallsBackToNative(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer server.Close()
	xrayCalls := 0
	prober := &AutoProber{
		Xray: func(ctx context.Context, info linkinfo.Info, fn xray.TunnelFunc) (time.Duration, error) {
			xrayCalls++
			return 0, &xray.UnsupportedError{Reason: "test"}
		},
		Native:    true,
		ProbeURLs: []string{server.URL},
		Timeout:   2 * time.Second,
	}
	// An http:// proxy link pointing at a minimal CONNECT proxy in front of
	// the test server.
	proxyAddress := connectProxy(t)
	outcome := prober.Probe(context.Background(), "http://"+proxyAddress, linkinfo.Info{})
	if !outcome.OK || outcome.Engine != "native" || xrayCalls != 1 {
		t.Fatalf("expected native fallback success, got %+v (xray calls %d)", outcome, xrayCalls)
	}
	prober.Xray = func(ctx context.Context, info linkinfo.Info, fn xray.TunnelFunc) (time.Duration, error) {
		return 0, errors.New("timeout")
	}
	if outcome := prober.Probe(context.Background(), "http://127.0.0.1:1", linkinfo.Info{}); outcome.OK || outcome.Engine != "xray" {
		t.Fatalf("a real xray failure must not fall back: %+v", outcome)
	}
	prober.Native = false
	prober.Xray = nil
	if outcome := prober.Probe(context.Background(), "http://127.0.0.1:1", linkinfo.Info{}); outcome.Unsupported == "" {
		t.Fatalf("no engine means unsupported: %+v", outcome)
	}
}

// connectProxy starts a tiny HTTP CONNECT proxy and returns its address.
// It does not depend on how net/http's server treats CONNECT, which changed
// between Go releases.
func connectProxy(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer client.Close()
				reader := bufio.NewReader(client)
				request, err := http.ReadRequest(reader)
				if err != nil || request.Method != http.MethodConnect {
					return
				}
				upstream, err := net.Dial("tcp", request.Host)
				if err != nil {
					_, _ = client.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
					return
				}
				defer upstream.Close()
				_, _ = client.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
				go func() { _, _ = io.Copy(upstream, reader) }()
				_, _ = io.Copy(client, upstream)
			}()
		}
	}()
	return listener.Addr().String()
}

func TestInterleaveByProtocol(t *testing.T) {
	now := time.Now()
	store := &Store{Data: Data{Records: map[string]*Record{
		"ss-1": {Protocol: domain.ProtocolShadowsocks, LastSeen: now},
		"ss-2": {Protocol: domain.ProtocolShadowsocks, LastSeen: now},
		"ss-3": {Protocol: domain.ProtocolShadowsocks, LastSeen: now},
		"vl-1": {Protocol: domain.ProtocolVLESS, LastSeen: now.Add(-time.Minute)},
		"vl-2": {Protocol: domain.ProtocolVLESS, LastSeen: now},
	}}}
	got := interleaveByProtocol(store, []string{"ss-1", "ss-2", "ss-3", "vl-1", "vl-2"}, now)
	want := []string{"ss-1", "vl-2", "ss-2", "vl-1", "ss-3"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestAutoProberRoutesQUICToSingBox(t *testing.T) {
	info, err := linkinfo.Parse("hysteria2://pw@example.com:443")
	if err != nil {
		t.Fatal(err)
	}
	prober := &AutoProber{
		Xray: func(ctx context.Context, info linkinfo.Info, fn xray.TunnelFunc) (time.Duration, error) {
			t.Fatal("hysteria2 must not reach xray")
			return 0, nil
		},
		Native: true,
	}
	if prober.Testable(domain.ProtocolHysteria2) || prober.Testable(domain.ProtocolTUIC) {
		t.Fatal("without sing-box QUIC protocols are not testable")
	}
	if outcome := prober.Probe(context.Background(), "hysteria2://pw@example.com:443", info); outcome.Unsupported == "" {
		t.Fatalf("no sing-box means unsupported, got %+v", outcome)
	}
	prober.SingBox = func(ctx context.Context, info linkinfo.Info, fn xray.TunnelFunc) (time.Duration, error) {
		return 42 * time.Millisecond, nil
	}
	if !prober.Testable(domain.ProtocolTUIC) || !prober.Testable(domain.ProtocolVLESS) {
		t.Fatal("sing-box makes TUIC testable and keeps VLESS testable")
	}
	if outcome := prober.Probe(context.Background(), "hysteria2://pw@example.com:443", info); !outcome.OK || outcome.Engine != "sing-box" {
		t.Fatalf("outcome = %+v", outcome)
	}
	prober.SingBox = func(ctx context.Context, info linkinfo.Info, fn xray.TunnelFunc) (time.Duration, error) {
		return 0, errors.New("handshake timeout")
	}
	if outcome := prober.Probe(context.Background(), "hysteria2://pw@example.com:443", info); outcome.OK || outcome.Err == "" || outcome.Engine != "sing-box" {
		t.Fatalf("a sing-box failure is a failed test, got %+v", outcome)
	}
}

func TestSelectForTestingWithIncludesQUICOnlyWhenTestable(t *testing.T) {
	now := time.Now()
	store := &Store{Data: Data{Records: map[string]*Record{
		"hy": {Protocol: domain.ProtocolHysteria2, LastSeen: now},
		"vl": {Protocol: domain.ProtocolVLESS, LastSeen: now},
	}}}
	settings := settingsForTest()
	if got := SelectForTesting(store, []string{"hy", "vl"}, now, settings); len(got) != 1 || got[0] != "vl" {
		t.Fatalf("default selection = %v", got)
	}
	withQUIC := func(p domain.Protocol) bool { return true }
	if got := SelectForTestingWith(store, []string{"hy", "vl"}, now, settings, withQUIC); len(got) != 2 {
		t.Fatalf("selection with sing-box = %v", got)
	}
}

func TestSelectForTestingScarceProtocolsFirst(t *testing.T) {
	now := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	store := &Store{Data: Data{Records: map[string]*Record{}}}
	var keys []string
	for i := 0; i < 40; i++ {
		key := "ss-fresh"
		if i > 0 {
			key += string(rune('a' + i%26))
		}
		key += "-" + string(rune('0'+i/26))
		store.Data.Records[key] = &Record{Protocol: domain.ProtocolShadowsocks, LastSeen: now}
		keys = append(keys, key)
	}
	store.Data.Records["trojan-fresh"] = &Record{Protocol: domain.ProtocolTrojan, LastSeen: now}
	store.Data.Records["trojan-good"] = &Record{Protocol: domain.ProtocolTrojan, History: []Result{{At: now.Unix() - 3600, OK: true}}, LastSeen: now}
	keys = append(keys, "trojan-fresh", "trojan-good")
	settings := domain.QualitySettings{Tester: domain.TesterSettings{MaxTestsPerRun: 4, Concurrency: 2, BudgetSeconds: 5}}.WithDefaults()
	order := SelectForTesting(store, keys, now, settings)
	if len(order) != 4 || order[0] != "trojan-good" || order[1] != "trojan-fresh" {
		t.Fatalf("scarce trojan must be tested first, got %v", order)
	}
}
