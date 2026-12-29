package quality

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/xray"
)

func TestParseExitBody(t *testing.T) {
	trace := "fl=1\nh=www.cloudflare.com\nip=9.9.9.9\nts=1\nloc=de\nwarp=off\n"
	if got := ParseExitBody(trace); got.IP != "9.9.9.9" || got.Loc != "DE" {
		t.Fatalf("trace: %+v", got)
	}
	if got := ParseExitBody(" 2606:4700::1111 \n"); got.IP != "2606:4700::1111" || got.Loc != "" {
		t.Fatalf("plain ip: %+v", got)
	}
	for _, body := range []string{"ip=10.0.0.1\nloc=US", "127.0.0.1", "<html>blocked</html>", "ip=1.2.3.4\nloc=XX"} {
		got := ParseExitBody(body)
		if body == "ip=1.2.3.4\nloc=XX" {
			if got.IP != "1.2.3.4" || got.Loc != "" {
				t.Fatalf("unknown loc must be dropped: %+v", got)
			}
			continue
		}
		if got.IP != "" {
			t.Fatalf("%q must not give an exit IP: %+v", body, got)
		}
	}
}

func TestExitDetectorFallsBack(t *testing.T) {
	client := &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) {
		if r.URL.Host == "first.test" {
			return 503, "down"
		}
		return 200, "8.8.8.8\n"
	})}
	detector := &ExitDetector{URLs: []string{"https://first.test/cdn-cgi/trace", "https://second.test/"}, Timeout: time.Second}
	got, err := detector.Detect(context.Background(), client)
	if err != nil || got.IP != "8.8.8.8" {
		t.Fatalf("fallback: %+v %v", got, err)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		info *IPInfo
		want string
	}{
		{nil, ClassUnknown},
		{&IPInfo{GeoOK: false}, ClassUnknown},
		{&IPInfo{GeoOK: true}, ClassResidential},
		{&IPInfo{GeoOK: true, Hosting: true}, ClassDatacenter},
		// Datacenter never becomes residential, even with the mobile flag.
		{&IPInfo{GeoOK: true, Hosting: true, Mobile: true}, ClassDatacenter},
		{&IPInfo{GeoOK: true, Proxy: true}, ClassFlagged},
		{&IPInfo{GeoOK: true, Mobile: true, Listed: []string{"zone"}}, ClassFlagged},
		{&IPInfo{GeoOK: true, ISP: "GTHost", AS: "AS63023 GTHost"}, ClassDatacenter},
		{&IPInfo{GeoOK: true, ISP: "Virtual Machine Solutions LLC"}, ClassDatacenter},
		{&IPInfo{GeoOK: true, ISP: "Deutsche Telekom AG", AS: "AS3320 Deutsche Telekom AG"}, ClassResidential},
	}
	keywords := domain.QualitySettings{}.WithDefaults().Residential.DatacenterKeywords
	for _, c := range cases {
		if got := Classify(c.info, keywords...); got != c.want {
			t.Fatalf("%+v: got %s want %s", c.info, got, c.want)
		}
	}
}

func TestJudgeAI(t *testing.T) {
	probes := domain.QualitySettings{}.WithDefaults().AICheck.Probes
	byName := map[string]domain.AIProbe{}
	for _, probe := range probes {
		byName[probe.Name] = probe
	}
	cases := []struct {
		probe    string
		status   int
		location string
		body     string
		want     string
	}{
		{"chatgpt", 200, "", "ip=1.1.1.1\nloc=DE\n", AIOK},
		{"chatgpt", 200, "", "ip=1.1.1.1\nloc=IR\n", AIBlocked},
		{"chatgpt", 403, "", "challenge", AIUnknown},
		{"openai_api", 401, "", `{"error":{"code":"invalid_api_key"}}`, AIOK},
		{"openai_api", 403, "", `{"error":{"code":"unsupported_country_region_territory"}}`, AIBlocked},
		{"openai_api", 403, "", `cloudflare`, AIUnknown},
		{"gemini", 200, "", `x,2,1,200,"IRL",y`, AIOK},
		{"gemini", 200, "", `x,2,1,200,"IRN",y`, AIBlocked},
		{"gemini", 302, "https://consent.google.com/", ``, AIUnknown},
		{"claude", 200, "", "loc=RU", AIBlocked},
	}
	for _, c := range cases {
		if got := judgeAI(byName[c.probe], c.status, c.location, c.body); got != c.want {
			t.Fatalf("%s %d %q: got %s want %s", c.probe, c.status, c.body, got, c.want)
		}
	}
	for _, probe := range probes {
		if strings.ToUpper(probe.Method) != "" && strings.ToUpper(probe.Method) != "GET" && strings.ToUpper(probe.Method) != "HEAD" {
			t.Fatalf("probe %s must be read-only", probe.Name)
		}
	}
}

func TestCheckAINeverSendsCredentials(t *testing.T) {
	var mu sync.Mutex
	var seen []*http.Request
	client := &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) {
		mu.Lock()
		seen = append(seen, r)
		mu.Unlock()
		switch r.URL.Host {
		case "api.openai.com":
			return 401, `{"error":{}}`
		case "gemini.google.com":
			return 200, "nothing"
		}
		return 200, "loc=US"
	})}
	probes := domain.QualitySettings{}.WithDefaults().AICheck.Probes
	result := CheckAI(context.Background(), client, probes, 2, time.Second)
	if result.Status != AIOK || result.Probes["gemini"] != AIUnknown || result.Probes["openai_api"] != AIOK {
		t.Fatalf("unexpected result %+v", result)
	}
	for _, r := range seen {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Fatalf("probe must be an anonymous GET: %s %v", r.Method, r.Header)
		}
	}
	blocked := CheckAI(context.Background(), &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) { return 200, "loc=CN" })}, probes, 2, time.Second)
	if blocked.Status != AIBlocked {
		t.Fatalf("a blocking probe must win: %+v", blocked)
	}
	none := CheckAI(context.Background(), &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) { return 500, "" })}, probes, 2, time.Second)
	if none.Status != AIUnknown {
		t.Fatalf("errors must be unknown: %+v", none)
	}
}

func TestUniqueLinks(t *testing.T) {
	a := "vless://" + testUUID + "@1.2.3.4:443?security=tls&sni=a.example#one"
	b := "vless://" + testUUID + "@1.2.3.4:443?sni=a.example&security=tls#two"
	c := "trojan://pw@5.6.7.8:443#x"
	got := UniqueLinks([]string{a, b, c, c, "not a link", "not a link"})
	if len(got) != 3 || got[0] != a || got[1] != c {
		t.Fatalf("unexpected %v", got)
	}
}

// routeTransport answers every request from a function, standing in for a
// tunnel in tests.
type routeTransport func(*http.Request) (int, string)

func (f routeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	status, body := f(r)
	header := http.Header{}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: header, Request: r}, nil
}

// fakeTunnel answers tests per link: links in exits work and their tunnel
// exits from the given IP.
type fakeTunnel struct {
	mu      sync.Mutex
	exits   map[string]string // link -> exit IP
	tunnels int
}

func (f *fakeTunnel) Probe(ctx context.Context, value string, info linkinfo.Info) Outcome {
	return f.ProbeTunnel(ctx, value, info, nil)
}

func (f *fakeTunnel) ProbeTunnel(ctx context.Context, value string, info linkinfo.Info, fn xray.TunnelFunc) Outcome {
	exit, ok := f.exits[value]
	if !ok && fn == nil && strings.HasPrefix(info.Server, "104.16.0.") {
		return Outcome{OK: true, Latency: 90 * time.Millisecond, Engine: "fake"}
	}
	if !ok {
		return Outcome{Err: "dead", Engine: "fake"}
	}
	if fn != nil {
		f.mu.Lock()
		f.tunnels++
		f.mu.Unlock()
		fn(ctx, &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) {
			switch r.URL.Host {
			case "exit.test":
				return 200, "ip=" + exit + "\nloc=NL\n"
			case "ai-api.test":
				if strings.HasSuffix(exit, ".77") {
					return 403, `{"error":{"code":"unsupported_country_region_territory"}}`
				}
				return 401, `{}`
			default:
				return 200, "loc=NL"
			}
		})})
	}
	return Outcome{OK: true, Latency: 120 * time.Millisecond, Engine: "fake"}
}

func TestPipelinePhase3ResidentialAndAI(t *testing.T) {
	root := t.TempDir()
	paths := config.DefaultPaths(root)
	for _, dir := range []string{paths.ConfigDir, paths.OutputDir, paths.ReportsDir, filepath.Join(paths.DataDir, "state")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(paths.ChannelsFile(), []byte("url,enabled,note\nhttps://t.me/s/chan,true,\n"), 0644); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	home := "vless://" + testUUID + "@cdn.example:443?security=tls&sni=cdn.example&type=ws#home"
	homeCopy := "vless://" + testUUID + "@cdn.example:443?sni=cdn.example&type=ws&security=tls#copy"
	dc := "trojan://pw@2.2.2.2:443?sni=dc.example#dc"
	flagged := "trojan://pw@3.3.3.3:443?sni=fl.example#flag"
	data := state.Data{Entries: map[string]state.Entry{
		home:     entry(home, domain.ProtocolVLESS, now.Add(-2*time.Minute), "https://t.me/s/chan"),
		homeCopy: entry(homeCopy, domain.ProtocolVLESS, now.Add(-time.Minute), "https://t.me/s/chan"),
		dc:       entry(dc, domain.ProtocolTrojan, now.Add(-time.Minute), "https://t.me/s/chan"),
		flagged:  entry(flagged, domain.ProtocolTrojan, now.Add(-time.Minute), "https://t.me/s/chan"),
	}}
	tunnel := &fakeTunnel{exits: map[string]string{homeCopy: "11.0.0.1", dc: "11.0.0.77", flagged: "11.0.0.66"}}
	var geoRequests int32
	geo := fakeGeoServer(t, "10", &geoRequests)
	defer geo.Close()
	enabled := true
	settings := domain.CollectorSettings{Quality: domain.QualitySettings{
		Enabled:   &enabled,
		BestSizes: []int{10},
		GeoIP:     domain.GeoIPSettings{Endpoint: geo.URL, AllowInsecureHTTP: true},
		CleanIP:   domain.CleanIPSettings{DNSBL: []string{"good.example"}},
		ExitIP:    domain.ExitIPSettings{URLs: []string{"https://exit.test/cdn-cgi/trace"}},
		AICheck: domain.AICheckSettings{MinOK: 2, Probes: []domain.AIProbe{
			{Name: "trace", URL: "https://ai-trace.test/cdn-cgi/trace", TraceLoc: true},
			{Name: "api", URL: "https://ai-api.test/v1/models", OKStatus: []int{401}, BlockedContains: []string{"unsupported_country"}},
		}},
		CDNClean: domain.CDNCleanSettings{SampleSize: 20, KeepTop: 3},
	}}
	cdnScanner, cdnClient := offlineCDN(t, "104.16.0.0/24\n")
	opts := Options{
		Paths: paths, Settings: settings, Now: now,
		Prober: tunnel, ProberName: "fake",
		LookupIP: func(ctx context.Context, host string) ([]net.IP, error) {
			if host == "cdn.example" {
				return []net.IP{net.ParseIP("104.16.0.77")}, nil
			}
			return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
		},
		LookupHost:     fakeDNS(nil, nil),
		GeoSpacing:     time.Millisecond,
		Getenv:         func(string) string { return "" },
		Logf:           t.Logf,
		CDNScanner:     cdnScanner,
		CDNHTTPClient:  cdnClient,
		ListHTTPClient: offlineLists("11.0.0.77/32\n", "11.0.0.66/32\n"),
		RiskHTTPClient: offlineRisk("Residential", 0, "no"),
	}
	summary, err := Run(context.Background(), data, opts)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Tests.ExitFound != 3 || summary.Outputs.ExitKnown != 3 {
		t.Fatalf("exit IPs: tests=%+v outputs=%+v", summary.Tests, summary.Outputs)
	}
	if summary.Outputs.Classes[ClassResidential] != 1 || summary.Outputs.Classes[ClassDatacenter] != 1 || summary.Outputs.Classes[ClassFlagged] != 1 {
		t.Fatalf("classes: %+v", summary.Outputs.Classes)
	}
	// The CDN server IP (hosting) must not decide the class: the exit does.
	out := paths.OutputDir
	residential := readLines(t, filepath.Join(out, "residential", "configs.txt"))
	if len(residential) != 1 || !strings.Contains(residential[0], "cdn.example") {
		t.Fatalf("residential: %v", residential)
	}
	if lines := readLines(t, filepath.Join(out, "residential", "countries", "DE.txt")); len(lines) != 1 {
		t.Fatalf("residential country file: %v", lines)
	}
	var doc struct {
		IPs []ResidentialEntry `json:"ips"`
	}
	content, err := os.ReadFile(filepath.Join(out, "residential", "ips.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &doc); err != nil || len(doc.IPs) != 1 || doc.IPs[0].ExitIP != "11.0.0.1" || doc.IPs[0].ASN != "AS1" || !doc.IPs[0].AIOK {
		t.Fatalf("ips.json: %s", content)
	}
	// AI: flagged is never checked; the datacenter exit is blocked.
	if summary.AI.Planned != 2 || summary.AI.OK != 1 || summary.AI.Blocked != 1 {
		t.Fatalf("ai stats: %+v", summary.AI)
	}
	ai := readLines(t, filepath.Join(out, "ai", "configs.txt"))
	if len(ai) != 1 || !strings.Contains(ai[0], "cdn.example") || !strings.Contains(ai[0], "AI") {
		t.Fatalf("ai output: %v", ai)
	}
	// The CDN-fronted config is rewritten to the clean IPs (the fake
	// tunnel accepts every 104.16.0.x variant).
	if summary.CDN.Bases != 1 || summary.CDN.Clean != 3 || summary.CDN.Working != 3 {
		t.Fatalf("cdn clean: %+v", summary.CDN)
	}
	if lines := readLines(t, filepath.Join(out, "cdn_clean", "configs.txt")); len(lines) != 3 || !strings.Contains(lines[0], "104.16.0.") {
		t.Fatalf("cdn_clean/configs.txt: %v", lines)
	}

	// Global de-duplication: the renamed copy of the same config appears once.
	assertNoDuplicateLinks(t, out)

	if summary.ListDatacenter != 1 || summary.ListVPN != 1 {
		t.Fatalf("range lists: datacenter=%d vpn=%d", summary.ListDatacenter, summary.ListVPN)
	}
	// One test is not stable enough for the strict tier.
	if summary.Outputs.Strict != 0 {
		t.Fatalf("strict after one test: %d", summary.Outputs.Strict)
	}

	// A second run reuses cached exit and AI results.
	before := tunnel.tunnels
	if _, err := Run(context.Background(), data, opts); err != nil {
		t.Fatal(err)
	}
	if tunnel.tunnels != before {
		t.Fatalf("cached exit/AI results must not reopen tunnels: %d -> %d", before, tunnel.tunnels)
	}

	// After enough passing tests the config is a strict candidate, but a
	// hosting verdict from proxycheck.io keeps it out.
	opts.RiskHTTPClient = offlineRisk("Hosting", 66, "no")
	for run := 0; run < 3; run++ {
		opts.Now = now.Add(time.Duration(run+1) * time.Hour)
		if summary, err = Run(context.Background(), data, opts); err != nil {
			t.Fatal(err)
		}
	}
	if summary.Outputs.Strict != 0 || summary.Outputs.Residential != 1 {
		t.Fatalf("hosting verdict: strict=%d residential=%d", summary.Outputs.Strict, summary.Outputs.Residential)
	}
	// Once that verdict expires, a residential one lets it in.
	opts.RiskHTTPClient = offlineRisk("Residential", 0, "no")
	opts.Settings.Quality.RiskCheck.CacheTTLHours = 1
	opts.Now = now.Add(5 * time.Hour)
	if summary, err = Run(context.Background(), data, opts); err != nil {
		t.Fatal(err)
	}
	strict := readLines(t, filepath.Join(out, "strict", "configs.txt"))
	if summary.Outputs.Strict != 1 || len(strict) != 1 || !strings.Contains(strict[0], "cdn.example") {
		t.Fatalf("strict: %d %v", summary.Outputs.Strict, strict)
	}

	// The same exit in a public VPN range list is flagged and leaves both
	// the residential and the strict lists.
	opts.ListHTTPClient = offlineLists("11.0.0.77/32\n", "11.0.0.0/24\n")
	if summary, err = Run(context.Background(), data, opts); err != nil {
		t.Fatal(err)
	}
	if summary.Outputs.Residential != 0 || summary.Outputs.Strict != 0 {
		t.Fatalf("vpn-listed exit kept: residential=%d strict=%d", summary.Outputs.Residential, summary.Outputs.Strict)
	}
}

// offlineRisk answers proxycheck.io lookups with one verdict for every IP.
func offlineRisk(kind string, risk int, vpn string) *http.Client {
	return &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) {
		_ = r.ParseForm()
		body := `{"status":"ok"`
		for _, ip := range strings.Split(r.PostForm.Get("ips"), ",") {
			body += fmt.Sprintf(`,%q:{"type":%q,"risk":%d,"vpn":%q,"proxy":"no"}`, ip, kind, risk, vpn)
		}
		return 200, body + "}"
	})}
}

// offlineLists serves the datacenter and VPN range lists without network.
func offlineLists(datacenter, vpn string) *http.Client {
	return &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) {
		if strings.Contains(r.URL.Path, "/vpn/") {
			return 200, vpn
		}
		return 200, datacenter
	})}
}

func assertNoDuplicateLinks(t *testing.T, root string) {
	t.Helper()
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".txt") || strings.HasSuffix(path, "_base64.txt") {
			return err
		}
		lines := readLines(t, path)
		if len(UniqueLinks(lines)) != len(lines) {
			t.Fatalf("%s lists a config twice: %v", path, lines)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
