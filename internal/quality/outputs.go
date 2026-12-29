package quality

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/clientfmt"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// Ranked is a config with everything the outputs need.
type Ranked struct {
	Key      string
	Value    string // renamed link
	Info     linkinfo.Info
	Protocol domain.Protocol
	Country  string
	IP       string
	Latency  int
	Score    float64
	Working  bool
	Current  bool // collected within the last 24 hours
	Clean    bool
	IPInfo   *IPInfo
	// Phase 3: exit IP, its class and the AI-readiness tag.
	ExitIP string
	// ReputationIP is the address the clean/residential/AI verdicts were
	// judged on: the exit IP when known, else the server IP. Clean-IP
	// outputs must list this address, not the server behind a CDN.
	ReputationIP string
	Class        string
	Residential  bool // working + residential exit + not flagged
	AIOK         bool
	// Strict: residential by ip-api and the range lists, clean, every AI
	// probe ok and stable over the recent tests.
	Strict bool
	// StrictBase: every strict check except the proxycheck.io verdict
	// (the candidates that verdict is looked up for).
	StrictBase bool
}

// reputationIP is the judged address, falling back to the server IP for
// records built before the field existed.
func (r Ranked) reputationIP() string {
	if r.ReputationIP != "" {
		return r.ReputationIP
	}
	return r.IP
}

// CleanEntry is one row of output/clean_ip/clean_ips.json.
type CleanEntry struct {
	IP        string   `json:"ip"`
	Country   string   `json:"country"`
	ISP       string   `json:"isp,omitempty"`
	Org       string   `json:"org,omitempty"`
	AS        string   `json:"as,omitempty"`
	Hosting   bool     `json:"hosting"`
	LatencyMs int      `json:"latency_ms"`
	Protocols []string `json:"protocols"`
	Configs   int      `json:"configs"`
	Score     float64  `json:"best_score"`
	DNSBL     []string `json:"dnsbl_checked"`
	// AdvisoryListings are informational DNSBL hits (no reverse DNS,
	// backscatter); they are reported but do not make the IP dirty.
	AdvisoryListings []string `json:"advisory_listings,omitempty"`
	ASNCountry       string   `json:"asn_country,omitempty"`
	// ASNCountryMismatch is a weak signal only, never a verdict.
	ASNCountryMismatch bool `json:"asn_country_mismatch,omitempty"`
}

// dirWriter collects files for one output directory and swaps it in
// atomically, so stale files (a country that disappeared) do not linger.
type dirWriter struct {
	root  string
	files map[string][]byte
}

func newDir(root string) *dirWriter { return &dirWriter{root: root, files: map[string][]byte{}} }

func (d *dirWriter) lines(name string, values []string) {
	content := ""
	if len(values) > 0 {
		content = strings.Join(values, "\n") + "\n"
	}
	d.files[name] = []byte(content)
}

// subscription writes the plain list and its base64 subscription twin.
// Links are de-duplicated by identity (same server and credential), so no
// output file ever lists one config twice.
func (d *dirWriter) subscription(name string, values []string) {
	values = UniqueLinks(values)
	d.lines(name+".txt", values)
	d.files[name+"_base64.txt"] = []byte(base64.StdEncoding.EncodeToString([]byte(strings.Join(values, "\n"))) + "\n")
}

func (d *dirWriter) commit() error {
	next := d.root + ".next"
	if err := os.RemoveAll(next); err != nil {
		return err
	}
	for name, content := range d.files {
		path := filepath.Join(next, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, content, 0644); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(next, 0755); err != nil {
		return err
	}
	if err := os.RemoveAll(d.root); err != nil {
		return err
	}
	return os.Rename(next, d.root)
}

func values(items []Ranked) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Value)
	}
	return out
}

// UniqueLinks drops links whose identity was already listed; see
// linkinfo.UniqueLinks.
func UniqueLinks(values []string) []string { return linkinfo.UniqueLinks(values) }

// ResidentialEntry is one row of output/residential/ips.json.
type ResidentialEntry struct {
	ExitIP     string   `json:"exit_ip"`
	Country    string   `json:"country"`
	ISP        string   `json:"isp,omitempty"`
	Org        string   `json:"org,omitempty"`
	ASN        string   `json:"asn,omitempty"`
	Mobile     bool     `json:"mobile"`
	LatencyMs  int      `json:"latency_ms"`
	Protocols  []string `json:"protocols"`
	Configs    int      `json:"configs"`
	AIOK       bool     `json:"ai_ok"`
	ASNCountry string   `json:"asn_country,omitempty"`
	// ASNCountryMismatch is a weak signal only, never a verdict.
	ASNCountryMismatch bool `json:"asn_country_mismatch,omitempty"`
}

// OutputStats summarizes the written outputs.
type OutputStats struct {
	Best map[int]int
	// BestByProtocol is the protocol mix of each best_N list.
	BestByProtocol map[int]map[string]int
	// BestShape is the config-shape mix (Reality / port 443 / raw IP)
	// of each best_N list, for the quality report.
	BestShape map[int]ShapeStats
	// BalanceNotes explains unfilled protocol reservations per best_N.
	BalanceNotes []string
	LowPing      int
	// Light is the size of the light 20-config pack.
	Light int
	// Iran is the size of the published Iran tier; IranEligible is how
	// many working configs cleared the IranScore threshold in total.
	Iran         int
	IranEligible int
	// Fast/Secure are the published sizes of the fast and secure tiers;
	// the Eligible counters are how many working configs qualified.
	Fast           int
	FastEligible   int
	Secure         int
	SecureEligible int
	// ProfileDropped counts configs removed from Clash/sing-box profiles
	// because the real client binary rejected them; ProfileValidated
	// says which formats were actually binary-validated this run.
	ProfileDropped   map[string]int
	ProfileValidated map[string]bool
	Working          int
	// Phase 3 counters, all over de-duplicated working configs.
	ExitKnown            int
	Residential          int
	ResidentialIPs       int
	AIOK                 int
	Strict               int
	StrictIPs            int
	Classes              map[string]int
	WorkingByCountry     map[string]int
	WorkingByProtocol    map[string]int
	ResidentialByCountry map[string]int
	AIByCountry          map[string]int
	Split                int
	Countries            int
	Clean                int
	CleanIPs             int
	ClashCount           int
	SingBoxSize          int
	// Chunks are the repository paths of output/working/chunks/subN, in order.
	Chunks []string
}

// WriteOutputs writes best/, working/, split/, clean_ip/, clash/ and
// singbox/ under outputDir.
func WriteOutputs(outputDir string, all []Ranked, settings domain.QualitySettings, cleanZones []string, now time.Time) (OutputStats, error) {
	stats := OutputStats{Best: map[int]int{}, BestByProtocol: map[int]map[string]int{}, BestShape: map[int]ShapeStats{}, Classes: map[string]int{}, WorkingByCountry: map[string]int{}, WorkingByProtocol: map[string]int{}, ResidentialByCountry: map[string]int{}, AIByCountry: map[string]int{}, ProfileDropped: map[string]int{}, ProfileValidated: map[string]bool{}}
	working := make([]Ranked, 0)
	for _, item := range all {
		if item.Working {
			working = append(working, item)
		}
	}
	// Curated order: Iran-reachable shape weighted over measured
	// quality (RankScore), not US latency alone.
	sortRanked(working)
	stats.Working = len(working)

	best := newDir(filepath.Join(outputDir, "best"))
	// best_N: identity-unique first (UniqueLinks would otherwise shrink a
	// balanced list), then balanced across protocols.
	// Curated tiers list each server account once (linkinfo.ServerKey):
	// copies of one inbound reposted with a different SNI subdomain or key
	// would otherwise fill several slots of a short list with one server
	// that fails all at once. working/ keeps every distinct link.
	uniqueWorking := uniqueServers(uniqueRanked(working))
	for _, size := range settings.BestSizes {
		top := BalancedTop(uniqueWorking, size, settings.BestBalance)
		best.subscription(fmt.Sprintf("best_%d", size), values(top))
		stats.Best[size] = len(top)
		stats.BestByProtocol[size] = protocolCounts(top)
		stats.BestShape[size] = shapeStats(top)
		for _, short := range BalanceShortfalls(uniqueWorking, size, settings.BestBalance) {
			stats.BalanceNotes = append(stats.BalanceNotes, fmt.Sprintf("best_%d: %s reserved %d slots but only %d working configs pass the quality floor", size, short.Protocol, short.Reserved, short.Available))
		}
	}
	lowPing := make([]Ranked, 0, len(working))
	for _, item := range uniqueServers(working) {
		if item.Latency > 0 {
			lowPing = append(lowPing, item)
		}
	}
	sort.SliceStable(lowPing, func(i, j int) bool {
		if lowPing[i].Latency != lowPing[j].Latency {
			return lowPing[i].Latency < lowPing[j].Latency
		}
		return lowPing[i].Key < lowPing[j].Key
	})
	lowPing = diverseTop(lowPing, settings.LowPingSize)
	best.subscription("low_ping", values(lowPing))
	stats.LowPing = len(lowPing)
	// Iran tier: working configs whose shape is most likely to stay
	// reachable from inside Iran (see IranScore; an estimate from config
	// properties, not an in-Iran measurement). Capped like best_200.
	iranTop, iranEligible := IranTop(uniqueWorking, 200)
	best.subscription("iran", values(iranTop))
	stats.Iran = len(iranTop)
	stats.IranEligible = iranEligible
	// Fast tier: lowest measured latency with a stable history (see
	// FastTop). Secure tier: verified-TLS/Reality transports only, no
	// allowInsecure (see SecureEligible). Both capped like best_200.
	fastTop, fastEligible := FastTop(uniqueWorking, 200)
	best.subscription("fast", values(fastTop))
	stats.Fast = len(fastTop)
	stats.FastEligible = fastEligible
	secureTop, secureEligible := SecureTop(uniqueWorking, 200)
	best.subscription("secure", values(secureTop))
	stats.Secure = len(secureTop)
	stats.SecureEligible = secureEligible
	// Light pack: the 20 best balanced configs for weak lines and
	// phones; small enough that clients import it instantly.
	lightTop := BalancedTop(uniqueWorking, 20, settings.BestBalance)
	best.subscription("light", values(lightTop))
	stats.Light = len(lightTop)
	// top.json: the highest RankScore working configs with their
	// measured latency, for the site's top-configs table, under the
	// farm caps so one operator cannot fill the table. The published
	// score is the combined RankScore (shape + quality), with the
	// IranScore beside it. No speed is published: none is measured,
	// and a fabricated number would mislead.
	type topEntry struct {
		Link      string  `json:"link"`
		Country   string  `json:"country"`
		Protocol  string  `json:"protocol"`
		LatencyMs int     `json:"latency_ms"`
		Score     float64 `json:"score"`
		IranScore int     `json:"iran_score"`
	}
	top := topTableTop(uniqueWorking, 20)
	entries := make([]topEntry, 0, len(top))
	for _, item := range top {
		entries = append(entries, topEntry{Link: item.Value, Country: item.Country, Protocol: linkinfo.ShortProtocol(item.Protocol), LatencyMs: item.Latency, Score: RankScore(item), IranScore: IranScore(item.Info)})
	}
	if encoded, err := json.MarshalIndent(map[string]any{"generated_at": now.UTC().Format(time.RFC3339), "configs": entries}, "", "  "); err == nil {
		best.files["top.json"] = append(encoded, '\n')
	}
	if err := best.commit(); err != nil {
		return stats, err
	}
	for _, item := range working {
		stats.WorkingByProtocol[linkinfo.ShortProtocol(item.Protocol)]++
		if len(item.Country) == 2 {
			stats.WorkingByCountry[item.Country]++
		}
		if item.ExitIP != "" {
			stats.ExitKnown++
			stats.Classes[item.Class]++
		}
	}
	if err := writeResidential(outputDir, working, settings, now, &stats); err != nil {
		return stats, err
	}
	if err := writeAI(outputDir, working, settings, now, &stats); err != nil {
		return stats, err
	}
	if err := writeStrict(outputDir, working, settings, now, &stats); err != nil {
		return stats, err
	}

	workingDir := newDir(filepath.Join(outputDir, "working"))
	workingDir.subscription("all", values(working))
	// chunks/subN: the same list, best first, in files of ChunkSize
	// configs for clients that refuse or choke on one large subscription.
	for i, chunk := range Chunks(UniqueLinks(values(working)), ChunkSize) {
		name := fmt.Sprintf("chunks/sub%d", i+1)
		workingDir.subscription(name, chunk)
		stats.Chunks = append(stats.Chunks, "output/working/"+name+"_base64.txt")
	}
	byProtocol, byCountry := group(working)
	for protocol, items := range byProtocol {
		workingDir.subscription("protocols/"+protocol, values(items))
	}
	for country, items := range byCountry {
		workingDir.subscription("countries/"+country, values(items))
	}
	if err := workingDir.commit(); err != nil {
		return stats, err
	}

	split := newDir(filepath.Join(outputDir, "split"))
	sorted := make([]Ranked, 0, len(all))
	for _, item := range all {
		if item.Current {
			sorted = append(sorted, item)
		}
	}
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })
	allProtocols, allCountries := group(sorted)
	for protocol, items := range allProtocols {
		split.subscription("protocols/"+protocol, values(items))
	}
	for country, items := range allCountries {
		split.subscription("countries/"+country, values(items))
	}
	if err := split.commit(); err != nil {
		return stats, err
	}
	stats.Split = len(sorted)
	// One country count everywhere: distinct exit-IP countries among
	// working configs (same basis as reports/README and the site).
	// Counting the split output included untested/failing configs and
	// disagreed with every other report.
	stats.Countries = len(stats.WorkingByCountry)

	if domain.On(settings.CleanIP.Enabled) {
		clean := newDir(filepath.Join(outputDir, "clean_ip"))
		var cleanItems []Ranked
		perIP := map[string]*CleanEntry{}
		for _, item := range working {
			if !item.Clean {
				continue
			}
			cleanItems = append(cleanItems, item)
			entry := perIP[item.reputationIP()]
			if entry == nil {
				// Same datacenter test as the residential class: ip-api's
				// hosting flag misses many VPS ranges (Datacamp, IPXO, ...),
				// which were labelled "residential/business" here.
				hosting := item.IPInfo.Hosting || HostingName(item.IPInfo, settings.Residential.DatacenterKeywords)
				entry = &CleanEntry{IP: item.reputationIP(), Country: item.Country, ISP: item.IPInfo.ISP, Org: item.IPInfo.Org, AS: item.IPInfo.AS, Hosting: hosting, LatencyMs: item.Latency, Score: item.Score, DNSBL: cleanZones,
					AdvisoryListings: advisoryListings(item.IPInfo), ASNCountry: item.IPInfo.ASNCountry, ASNCountryMismatch: item.IPInfo.ASNCountryMismatch()}
				perIP[item.reputationIP()] = entry
			}
			entry.Configs++
			if item.Latency > 0 && (entry.LatencyMs == 0 || item.Latency < entry.LatencyMs) {
				entry.LatencyMs = item.Latency
			}
			protocol := linkinfo.ShortProtocol(item.Protocol)
			if !contains(entry.Protocols, protocol) {
				entry.Protocols = append(entry.Protocols, protocol)
			}
		}
		entries := make([]CleanEntry, 0, len(perIP))
		for _, entry := range perIP {
			sort.Strings(entry.Protocols)
			entries = append(entries, *entry)
		}
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].LatencyMs != entries[j].LatencyMs {
				return entries[i].LatencyMs < entries[j].LatencyMs
			}
			return entries[i].IP < entries[j].IP
		})
		lines := make([]string, 0, len(entries))
		for _, entry := range entries {
			kind := "residential/business"
			if entry.Hosting {
				kind = "hosting/datacenter"
			}
			lines = append(lines, fmt.Sprintf("%s | %s %s | %s | %dms | %s", entry.IP, linkinfo.Flag(entry.Country), entry.Country, sanitize(entry.ISP), entry.LatencyMs, kind))
		}
		clean.subscription("clean_configs", values(cleanItems))
		clean.lines("clean_ips.txt", lines)
		document := map[string]any{
			"generated_at": now.UTC().Format(time.RFC3339),
			"definition":   "working (real connectivity test) + no abuse/proxy DNSBL listing (advisory listings are reported, not dirty) + not flagged as proxy/VPN by ip-api.com; hosting/datacenter IPs are allowed and reported, never labelled residential",
			"note":         "Checks run from GitHub Actions servers outside Iran; reachability inside Iran may differ.",
			"dnsbl_zones":  cleanZones,
			"ips":          entries,
		}
		encoded, err := json.MarshalIndent(document, "", "  ")
		if err != nil {
			return stats, err
		}
		clean.files["clean_ips.json"] = append(encoded, '\n')
		if err := clean.commit(); err != nil {
			return stats, err
		}
		stats.Clean = len(cleanItems)
		stats.CleanIPs = len(entries)
	}

	if domain.On(settings.ClientFormats.Enabled) {
		limit := settings.ClientFormats.MaxProxies
		if limit <= 0 {
			limit = 200
		}
		toProxy := func(item Ranked) clientfmt.Proxy {
			return clientfmt.Proxy{Name: linkinfo.Remark(item.Country, item.Protocol, item.Latency), Info: item.Info}
		}
		// Each profile draws from a pool larger than the profile size:
		// the tier's top list first, then the rest of the eligible
		// configs, so conversion and validation drops are backfilled
		// instead of shrinking the profile below the subscription size.
		poolCap := limit * 3
		iranAll, _ := IranTop(uniqueWorking, 0)
		fastAll, _ := FastTop(uniqueWorking, 0)
		secureAll, _ := SecureTop(uniqueWorking, 0)
		profiles := []struct {
			name  string
			pool  []Ranked
			limit int
		}{
			{"best", profilePool(BalancedTop(uniqueWorking, limit, settings.BestBalance), uniqueWorking, poolCap), limit},
			{"iran", profilePool(iranTop, iranAll, poolCap), limit},
			{"fast", profilePool(fastTop, fastAll, poolCap), limit},
			{"secure", profilePool(secureTop, secureAll, poolCap), limit},
			{"light", profilePool(lightTop, uniqueWorking, 60), len(lightTop)},
		}
		// Validate each profile with the real client binary when one is
		// available, dropping only the configs that break it; without a
		// binary the profile is published as rendered. All ten profiles
		// share one validation deadline so this stage stays bounded.
		validators := findValidators(settings)
		stats.ProfileValidated["clash"] = validators.clash != nil
		stats.ProfileValidated["singbox"] = validators.singbox != nil
		validationDeadline := time.Now().Add(profileValidationBudget)
		clashDir := newDir(filepath.Join(outputDir, "clash"))
		singDir := newDir(filepath.Join(outputDir, "singbox"))
		clashConvertible := func(proxy clientfmt.Proxy) bool {
			_, ok := clientfmt.ClashProxy(proxy)
			return ok
		}
		singConvertible := func(proxy clientfmt.Proxy) bool {
			_, ok := clientfmt.SingBoxOutbound(proxy)
			return ok
		}
		singRender := func(proxies []clientfmt.Proxy) ([]byte, int) {
			content, n, err := clientfmt.SingBox(proxies)
			if err != nil {
				return nil, 0
			}
			return append(content, '\n'), n
		}
		for _, profile := range profiles {
			clash, count, dropped := buildProfile(profile.pool, profile.limit, toProxy, clashConvertible, clientfmt.Clash, validators.clash, validationDeadline)
			clashDir.files[profile.name+".yaml"] = clash
			stats.ProfileDropped["clash"] += dropped
			if profile.name == "best" {
				stats.ClashCount = count
			}
			singbox, singCount, dropped := buildProfile(profile.pool, profile.limit, toProxy, singConvertible, singRender, validators.singbox, validationDeadline)
			if singbox != nil {
				singDir.files[profile.name+".json"] = singbox
			}
			stats.ProfileDropped["singbox"] += dropped
			if profile.name == "best" {
				stats.SingBoxSize = singCount
			}
		}
		if err := clashDir.commit(); err != nil {
			return stats, err
		}
		if err := singDir.commit(); err != nil {
			return stats, err
		}
	}
	// index.json: machine-readable summary of this run for the site and
	// third-party tools, so nobody has to scrape the reports.
	index := map[string]any{
		"generated_at":        now.UTC().Format(time.RFC3339),
		"working_configs":     stats.Working,
		"countries":           stats.Countries,
		"working_by_country":  stats.WorkingByCountry,
		"working_by_protocol": stats.WorkingByProtocol,
		"tiers": map[string]any{
			"iran":   map[string]int{"published": stats.Iran, "eligible": stats.IranEligible},
			"fast":   map[string]int{"published": stats.Fast, "eligible": stats.FastEligible},
			"secure": map[string]int{"published": stats.Secure, "eligible": stats.SecureEligible},
			"light":  map[string]int{"published": stats.Light},
		},
		"categories": map[string]int{
			"ai":          stats.AIOK,
			"residential": stats.Residential,
			"strict":      stats.Strict,
			"clean":       stats.Clean,
			"low_ping":    stats.LowPing,
		},
		"outputs": map[string]string{
			"best_50":      "output/best/best_50_base64.txt",
			"best_200":     "output/best/best_200_base64.txt",
			"iran":         "output/best/iran_base64.txt",
			"fast":         "output/best/fast_base64.txt",
			"secure":       "output/best/secure_base64.txt",
			"light":        "output/best/light_base64.txt",
			"low_ping":     "output/best/low_ping_base64.txt",
			"all":          "output/working/all_base64.txt",
			"ai":           "output/ai/configs_base64.txt",
			"residential":  "output/residential/configs_base64.txt",
			"strict":       "output/strict/configs_base64.txt",
			"clean":        "output/clean_ip/clean_configs_base64.txt",
			"cdn_clean":    "output/cdn_clean/configs_base64.txt",
			"clash_best":   "output/clash/best.yaml",
			"singbox_best": "output/singbox/best.json",
			"mtproto":      "output/mtproto/proxies.txt",
			"top":          "output/best/top.json",
		},
		"chunks":     stats.Chunks,
		"chunk_size": ChunkSize,
		"note":       "Tests run from GitHub Actions servers outside Iran; reachability inside Iran may differ. The Iran tier is an estimate from config properties, not an in-Iran measurement.",
	}
	if encoded, err := json.MarshalIndent(index, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(outputDir, "index.json"), append(encoded, '\n'), 0644)
	}
	return stats, nil
}

// uniqueRanked keeps the first item of each link identity.
func uniqueRanked(items []Ranked) []Ranked {
	seen := make(map[string]bool, len(items))
	out := make([]Ranked, 0, len(items))
	for _, item := range items {
		key := item.Value
		if key == "" {
			key = item.Key
		}
		if info, err := linkinfo.Parse(item.Value); err == nil {
			key = info.IdentityKey()
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out
}

// ChunkSize is the number of configs per output/working/chunks/subN file.
// It must match site.ChunkSize (the page text quotes it).
const ChunkSize = 500

// Chunks splits values into consecutive pieces of at most size items.
func Chunks(values []string, size int) [][]string {
	if size <= 0 {
		return nil
	}
	var out [][]string
	for start := 0; start < len(values); start += size {
		end := min(start+size, len(values))
		out = append(out, values[start:end])
	}
	return out
}

// uniqueServers keeps the first (best ranked) item of each server account;
// see linkinfo.ServerKey.
func uniqueServers(items []Ranked) []Ranked {
	seen := make(map[string]bool, len(items))
	out := make([]Ranked, 0, len(items))
	for _, item := range items {
		key := item.Value
		if key == "" {
			key = item.Key
		}
		if info, err := linkinfo.Parse(item.Value); err == nil {
			key = info.ServerKey()
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out
}

func protocolCounts(items []Ranked) map[string]int {
	counts := map[string]int{}
	for _, item := range items {
		counts[linkinfo.ShortProtocol(item.Protocol)]++
	}
	return counts
}

func group(items []Ranked) (map[string][]Ranked, map[string][]Ranked) {
	byProtocol := map[string][]Ranked{}
	byCountry := map[string][]Ranked{}
	for _, item := range items {
		protocol := linkinfo.ShortProtocol(item.Protocol)
		byProtocol[protocol] = append(byProtocol[protocol], item)
		if len(item.Country) == 2 {
			byCountry[item.Country] = append(byCountry[item.Country], item)
		}
	}
	return byProtocol, byCountry
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func sanitize(value string) string {
	value = strings.ReplaceAll(value, "|", "/")
	value = strings.ReplaceAll(value, "\n", " ")
	if value == "" {
		return "-"
	}
	return value
}

func writeResidential(outputDir string, working []Ranked, settings domain.QualitySettings, now time.Time, stats *OutputStats) error {
	if !domain.On(settings.Residential.Enabled) {
		return nil
	}
	dir := newDir(filepath.Join(outputDir, "residential"))
	var items []Ranked
	perIP := map[string]*ResidentialEntry{}
	for _, item := range working {
		if !item.Residential || item.IPInfo == nil {
			continue
		}
		items = append(items, item)
		entry := perIP[item.ExitIP]
		if entry == nil {
			entry = &ResidentialEntry{ExitIP: item.ExitIP, Country: item.Country, ISP: item.IPInfo.ISP, Org: item.IPInfo.Org, ASN: item.IPInfo.AS, Mobile: item.IPInfo.Mobile, LatencyMs: item.Latency, ASNCountry: item.IPInfo.ASNCountry, ASNCountryMismatch: item.IPInfo.ASNCountryMismatch()}
			perIP[item.ExitIP] = entry
		}
		entry.Configs++
		entry.AIOK = entry.AIOK || item.AIOK
		if item.Latency > 0 && (entry.LatencyMs == 0 || item.Latency < entry.LatencyMs) {
			entry.LatencyMs = item.Latency
		}
		if protocol := linkinfo.ShortProtocol(item.Protocol); !contains(entry.Protocols, protocol) {
			entry.Protocols = append(entry.Protocols, protocol)
		}
	}
	dir.subscription("configs", values(items))
	byCountry := map[string][]Ranked{}
	for _, item := range items {
		if len(item.Country) == 2 {
			byCountry[item.Country] = append(byCountry[item.Country], item)
		}
	}
	for country, list := range byCountry {
		dir.subscription("countries/"+country, values(list))
		stats.ResidentialByCountry[country] = len(UniqueLinks(values(list)))
	}
	entries := make([]ResidentialEntry, 0, len(perIP))
	for _, entry := range perIP {
		sort.Strings(entry.Protocols)
		entries = append(entries, *entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].LatencyMs != entries[j].LatencyMs {
			return entries[i].LatencyMs < entries[j].LatencyMs
		}
		return entries[i].ExitIP < entries[j].ExitIP
	})
	document := map[string]any{
		"generated_at": now.UTC().Format(time.RFC3339),
		"definition":   "working (real test) + exit IP seen through the tunnel is residential (ip-api: mobile, or neither hosting nor proxy) + never datacenter and never abuse/proxy-flagged (advisory DNSBL listings do not dirty)",
		"note":         "Classification comes from public databases and checks run from GitHub Actions servers outside Iran; results inside Iran may differ.",
		"ips":          entries,
	}
	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return err
	}
	dir.files["ips.json"] = append(encoded, '\n')
	stats.Residential = len(UniqueLinks(values(items)))
	stats.ResidentialIPs = len(entries)
	return dir.commit()
}

func writeStrict(outputDir string, working []Ranked, settings domain.QualitySettings, now time.Time, stats *OutputStats) error {
	if !domain.On(settings.Strict.Enabled) {
		return nil
	}
	dir := newDir(filepath.Join(outputDir, "strict"))
	var items []Ranked
	ips := map[string]bool{}
	for _, item := range working {
		if item.Strict {
			items = append(items, item)
			ips[item.ExitIP] = true
		}
	}
	dir.subscription("configs", values(items))
	probes := make([]string, 0, len(settings.AICheck.Probes))
	for _, probe := range settings.AICheck.Probes {
		probes = append(probes, probe.Name)
	}
	document := map[string]any{
		"generated_at": now.UTC().Format(time.RFC3339),
		"definition": fmt.Sprintf("working + exit IP residential by ip-api AND not in the public datacenter/VPN range lists + no DNSBL listing (all zones checked) + every AI probe ok + last %d tests passed and at least %.0f%% of recent tests passed%s",
			settings.Strict.MinTests, settings.Strict.MinSuccessRate*100, riskDefinition(settings.RiskCheck)),
		"ai_probes": probes,
		"note":      "The hardest tier. Checks run from GitHub Actions servers outside Iran with anonymous requests; no site can be guaranteed to accept an IP.",
		"configs":   len(UniqueLinks(values(items))),
		"exit_ips":  len(ips),
	}
	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return err
	}
	dir.files["status.json"] = append(encoded, '\n')
	stats.Strict = len(UniqueLinks(values(items)))
	stats.StrictIPs = len(ips)
	return dir.commit()
}

func writeAI(outputDir string, working []Ranked, settings domain.QualitySettings, now time.Time, stats *OutputStats) error {
	if !domain.On(settings.AICheck.Enabled) {
		return nil
	}
	dir := newDir(filepath.Join(outputDir, "ai"))
	var items []Ranked
	for _, item := range working {
		if item.AIOK {
			items = append(items, item)
		}
	}
	// Residential exits first: AI services are most tolerant of them.
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Residential != items[j].Residential {
			return items[i].Residential
		}
		return false
	})
	dir.subscription("configs", values(items))
	for _, item := range items {
		if len(item.Country) == 2 {
			stats.AIByCountry[item.Country]++
		}
	}
	probes := make([]string, 0, len(settings.AICheck.Probes))
	for _, probe := range settings.AICheck.Probes {
		probes = append(probes, probe.Name)
	}
	document := map[string]any{
		"generated_at": now.UTC().Format(time.RFC3339),
		"definition":   "working + every AI probe answered ok through the config's own tunnel + known exit IP with a clean, unflagged reputation (flagged/unknown exits are excluded)",
		"probes":       probes,
		"note":         "Anonymous requests only (no login, no account). Passing does not guarantee a service will accept the IP; checks run outside Iran.",
		"configs":      len(UniqueLinks(values(items))),
	}
	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return err
	}
	dir.files["status.json"] = append(encoded, '\n')
	stats.AIOK = len(UniqueLinks(values(items)))
	return dir.commit()
}

func riskDefinition(r domain.RiskCheckSettings) string {
	if !domain.On(r.Enabled) {
		return ""
	}
	return fmt.Sprintf(" + proxycheck.io: type %s, no VPN/proxy flag, no attack history, risk <= %d", strings.Join(r.AllowedTypes, "/"), r.MaxRisk)
}

// advisoryListings returns only the advisory DNSBL zones an IP is listed
// on (informational; never makes the IP dirty by itself).
func advisoryListings(info *IPInfo) []string {
	if info == nil {
		return nil
	}
	var out []string
	for _, zone := range info.Listed {
		if DNSBLKindOf(zone) == DNSBLAdvisory {
			out = append(out, zone)
		}
	}
	return out
}
