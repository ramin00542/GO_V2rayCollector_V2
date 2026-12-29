package quality

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/health"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/repository"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

func readLines(t *testing.T, path string) []string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.TrimSpace(string(content))
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func TestPipelineEndToEnd(t *testing.T) {
	root := t.TempDir()
	paths := config.DefaultPaths(root)
	for _, dir := range []string{paths.ConfigDir, paths.OutputDir, paths.ReportsDir, filepath.Join(paths.DataDir, "state")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	channels := "url,enabled,note\nhttps://t.me/s/chan_good,true,\nhttps://t.me/s/chan_bad,true,manual note\n"
	if err := os.WriteFile(paths.ChannelsFile(), []byte(channels), 0644); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	vmess := "vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"ps":"x","add":"vm.example","port":"443","id":"`+testUUID+`","net":"ws","path":"/","tls":"tls"}`))
	links := map[string]struct {
		protocol domain.Protocol
		channel  string
	}{
		"vless://" + testUUID + "@1.2.3.4:443?security=reality&sni=www.microsoft.com&pbk=KEY&sid=01#good": {domain.ProtocolVLESS, "https://t.me/s/chan_good"},
		"vless://" + testUUID + "@1.2.3.4:443?sni=www.microsoft.com&security=reality&pbk=KEY&sid=01#copy": {domain.ProtocolVLESS, "https://t.me/s/chan_bad"},
		"trojan://pw@1.2.3.66:443?sni=t.example.com#proxyflag":                                            {domain.ProtocolTrojan, "https://t.me/s/chan_good"},
		"ss://aes-256-gcm:pw@4.3.2.1:8388#listed":                                                         {domain.ProtocolShadowsocks, "https://t.me/s/chan_good"},
		vmess: {domain.ProtocolVMess, "https://t.me/s/chan_bad"},
		"vless://" + testUUID + "@7.7.7.7:443?security=tls&sni=v.example.com#dead": {domain.ProtocolVLESS, "https://t.me/s/chan_bad"},
		"hy2://pw@8.8.4.4:443?sni=h.example.com#quic":                              {domain.ProtocolHysteria2, "https://t.me/s/chan_bad"},
	}
	data := state.Data{Entries: map[string]state.Entry{}}
	offset := 0
	for link, meta := range links {
		offset++
		seen := now.Add(-time.Duration(offset) * time.Minute)
		data.Entries[link] = entry(link, meta.protocol, seen, meta.channel)
	}
	// The renamed copy is the most recent one so it wins de-duplication.
	copyLink := "vless://" + testUUID + "@1.2.3.4:443?sni=www.microsoft.com&security=reality&pbk=KEY&sid=01#copy"
	copyEntry := data.Entries[copyLink]
	copyEntry.LastSeenAt = now
	data.Entries[copyLink] = copyEntry

	prober := &fakeProber{results: map[string]Outcome{
		copyLink: {OK: true, Latency: 100 * time.Millisecond, Engine: "fake"},
		"trojan://pw@1.2.3.66:443?sni=t.example.com#proxyflag": {OK: true, Latency: 200 * time.Millisecond, Engine: "fake"},
		"ss://aes-256-gcm:pw@4.3.2.1:8388#listed":              {OK: true, Latency: 300 * time.Millisecond, Engine: "fake"},
	}}

	var geoRequests int32
	geo := fakeGeoServer(t, "10", &geoRequests)
	defer geo.Close()

	var telegramMu sync.Mutex
	var telegramBodies []string
	telegram := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		telegramMu.Lock()
		telegramBodies = append(telegramBodies, r.URL.Path+" "+string(body))
		telegramMu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer telegram.Close()

	enabled := true
	settings := domain.CollectorSettings{Quality: domain.QualitySettings{
		Enabled:        &enabled,
		BestSizes:      []int{2, 50},
		GeoIP:          domain.GeoIPSettings{Endpoint: geo.URL, AllowInsecureHTTP: true},
		CleanIP:        domain.CleanIPSettings{DNSBL: []string{"good.example"}},
		ChannelScoring: domain.ChannelScoringPolicy{MinSamples: 2, MinWorkingRatio: 0.5, AutoDisable: true},
		TelegramPost:   domain.TelegramPostSettings{Enabled: true, Top: 2},
		CDNClean:       domain.CDNCleanSettings{SampleSize: 10},
	}}
	cdnScanner, cdnClient := offlineCDN(t, "104.16.0.0/24\n")
	opts := Options{
		Paths: paths, Settings: settings, Now: now,
		Prober: prober, ProberName: "fake",
		LookupIP: func(ctx context.Context, host string) ([]net.IP, error) {
			if host == "vm.example" {
				return []net.IP{net.ParseIP("5.6.7.77")}, nil
			}
			return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
		},
		LookupHost: fakeDNS(map[string]bool{"1.2.3.4.good.example": true}, nil),
		GeoSpacing: time.Millisecond,
		Getenv: func(key string) string {
			return map[string]string{"TELEGRAM_BOT_TOKEN": "TOKEN", "TELEGRAM_CHAT_ID": "42"}[key]
		},
		TelegramAPIBase: telegram.URL,
		Logf:            t.Logf,
		CDNScanner:      cdnScanner,
		CDNHTTPClient:   cdnClient,
		ListHTTPClient:  offlineLists("", ""),
		RiskHTTPClient:  offlineRisk("Residential", 0, "no"),
	}
	summary, err := Run(context.Background(), data, opts)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Candidates != 6 || summary.Tests.Tested != 5 || summary.Tests.Working != 3 {
		t.Fatalf("unexpected summary %+v", summary)
	}

	out := paths.OutputDir
	best := readLines(t, filepath.Join(out, "best", "best_50.txt"))
	if len(best) != 3 {
		t.Fatalf("expected 3 working configs in best_50, got %v", best)
	}
	first, err := linkinfo.Parse(best[0])
	if err != nil || first.Remark != "🇩🇪 DE | vless | 100ms" {
		t.Fatalf("fastest config should lead with a uniform remark, got %q (%v)", first.Remark, err)
	}
	if lines := readLines(t, filepath.Join(out, "best", "best_2.txt")); len(lines) != 2 {
		t.Fatalf("best_2 must be capped, got %d", len(lines))
	}
	encoded, _ := os.ReadFile(filepath.Join(out, "best", "best_50_base64.txt"))
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil || string(decoded) != strings.Join(best, "\n") {
		t.Fatalf("base64 subscription must decode to the plain list: %v", err)
	}

	clean := readLines(t, filepath.Join(out, "clean_ip", "clean_configs.txt"))
	if len(clean) != 1 || !strings.Contains(clean[0], "@1.2.3.4:443") {
		t.Fatalf("only the unlisted, non-proxy IP is clean: %v", clean)
	}
	var cleanDoc struct {
		IPs []CleanEntry `json:"ips"`
	}
	content, _ := os.ReadFile(filepath.Join(out, "clean_ip", "clean_ips.json"))
	if err := json.Unmarshal(content, &cleanDoc); err != nil || len(cleanDoc.IPs) != 1 || cleanDoc.IPs[0].Country != "DE" || cleanDoc.IPs[0].LatencyMs != 100 {
		t.Fatalf("unexpected clean_ips.json: %s (%v)", content, err)
	}
	if ips := readLines(t, filepath.Join(out, "clean_ip", "clean_ips.txt")); len(ips) != 1 || !strings.HasPrefix(ips[0], "1.2.3.4 | ") {
		t.Fatalf("unexpected clean_ips.txt %v", ips)
	}

	if lines := readLines(t, filepath.Join(out, "split", "protocols", "hysteria2.txt")); len(lines) != 1 {
		t.Fatalf("hysteria2 must be in split outputs even though it is not probed: %v", lines)
	}
	if lines := readLines(t, filepath.Join(out, "working", "countries", "DE.txt")); len(lines) != 3 {
		t.Fatalf("working DE split: %v", lines)
	}
	for _, name := range []string{"working/all.txt", "working/protocols/ss.txt", "split/countries/DE_base64.txt"} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(name))); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}

	var clash map[string]any
	clashRaw, _ := os.ReadFile(filepath.Join(out, "clash", "best.yaml"))
	if err := yaml.Unmarshal(clashRaw, &clash); err != nil || len(clash["proxies"].([]any)) != 3 {
		t.Fatalf("invalid clash output: %v\n%s", err, clashRaw)
	}
	var singbox map[string]any
	singRaw, _ := os.ReadFile(filepath.Join(out, "singbox", "best.json"))
	if err := json.Unmarshal(singRaw, &singbox); err != nil {
		t.Fatalf("invalid sing-box output: %v", err)
	}

	loaded, err := repository.LoadChannels(paths.ChannelsFile())
	if err != nil {
		t.Fatal(err)
	}
	for _, channel := range loaded {
		if channel.Name == "chan_bad" && (channel.Enabled || !strings.HasPrefix(channel.Note, repository.AutoDisabledNote)) {
			t.Fatalf("chan_bad should be auto-disabled: %+v", channel)
		}
		if channel.Name == "chan_good" && !channel.Enabled {
			t.Fatal("chan_good must stay enabled")
		}
	}
	healthStore, err := health.Open(filepath.Join(paths.DataDir, "state", "health.json"))
	if err != nil {
		t.Fatal(err)
	}
	if record, _ := healthStore.Channel("chan_good"); record.TestedConfigs != 3 || record.WorkingRatio != 1 {
		t.Fatalf("unexpected channel health %+v", record)
	}

	if !summary.Posted || len(telegramBodies) != 1 || !strings.Contains(telegramBodies[0], "/botTOKEN/sendMessage") {
		t.Fatalf("expected one Telegram post, got %v", telegramBodies)
	}
	report, _ := os.ReadFile(filepath.Join(paths.ReportsDir, "quality.md"))
	if !strings.Contains(string(report), "Clean IP") || !strings.Contains(string(report), "chan_bad") {
		t.Fatalf("report misses sections:\n%s", report)
	}

	// A second run reuses the caches and respects the posting interval.
	before := geoRequests
	summary, err = Run(context.Background(), data, opts)
	if err != nil {
		t.Fatal(err)
	}
	if geoRequests != before {
		t.Fatalf("GeoIP results must be cached, requests went from %d to %d", before, geoRequests)
	}
	if summary.Posted || len(telegramBodies) != 1 {
		t.Fatal("Telegram post must respect min_interval_hours")
	}
	if _, err := os.Stat(filepath.Join(paths.DataDir, "state", "quality.json")); err != nil {
		t.Fatal(err)
	}
}

func TestPipelineDisabled(t *testing.T) {
	disabled := false
	summary, err := Run(context.Background(), state.Data{}, Options{Paths: config.DefaultPaths(t.TempDir()), Settings: domain.CollectorSettings{Quality: domain.QualitySettings{Enabled: &disabled}}, Now: time.Now()})
	if err != nil || summary.Engine != "" {
		t.Fatalf("disabled pipeline must do nothing: %+v %v", summary, err)
	}
}

func TestChunkMessages(t *testing.T) {
	lines := []string{strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)}
	messages := chunkMessages("head\n", lines, 100)
	if len(messages) != 2 {
		t.Fatalf("expected 2 chunks, got %d: %q", len(messages), messages)
	}
	for _, message := range messages {
		if len(message) > 100 {
			t.Fatalf("chunk over limit: %d", len(message))
		}
	}
}

func TestPostTopRequiresSecrets(t *testing.T) {
	store := &Store{Data: Data{Records: map[string]*Record{}}}
	_, err := PostTop(context.Background(), store, []Ranked{{Value: "x"}}, domain.TelegramPostSettings{Enabled: true, Top: 1, MinIntervalHours: 1}, func(string) string { return "" }, "", time.Now())
	if err == nil {
		t.Fatal("missing secrets must be reported")
	}
	posted, err := PostTop(context.Background(), store, []Ranked{{Value: "x"}}, domain.TelegramPostSettings{Enabled: false}, func(string) string { return "" }, "", time.Now())
	if posted || err != nil {
		t.Fatal("disabled posting is a no-op")
	}
}

func TestNetBudget(t *testing.T) {
	now := time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)
	full := 12 * time.Minute
	if got := NetBudget(full, time.Time{}, now); got != full {
		t.Fatalf("no deadline: %v", got)
	}
	if got := NetBudget(full, now.Add(20*time.Minute), now); got != full {
		t.Fatalf("plenty: %v", got)
	}
	if got := NetBudget(full, now.Add(8*time.Minute), now); got != 8*time.Minute-writeMargin {
		t.Fatalf("tight: %v", got)
	}
	if got := NetBudget(full, now.Add(time.Minute), now); got != time.Minute {
		t.Fatalf("floor: %v", got)
	}
}
