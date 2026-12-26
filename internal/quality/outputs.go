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
func (d *dirWriter) subscription(name string, values []string) {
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

// OutputStats summarizes the written outputs.
type OutputStats struct {
	Best        map[int]int
	Working     int
	Split       int
	Countries   int
	Clean       int
	CleanIPs    int
	ClashCount  int
	SingBoxSize int
}

// WriteOutputs writes best/, working/, split/, clean_ip/, clash/ and
// singbox/ under outputDir.
func WriteOutputs(outputDir string, all []Ranked, settings domain.QualitySettings, cleanZones []string, now time.Time) (OutputStats, error) {
	stats := OutputStats{Best: map[int]int{}}
	working := make([]Ranked, 0)
	for _, item := range all {
		if item.Working {
			working = append(working, item)
		}
	}
	sort.SliceStable(working, func(i, j int) bool {
		if working[i].Score != working[j].Score {
			return working[i].Score > working[j].Score
		}
		if working[i].Latency != working[j].Latency {
			return working[i].Latency < working[j].Latency
		}
		return working[i].Key < working[j].Key
	})
	stats.Working = len(working)

	best := newDir(filepath.Join(outputDir, "best"))
	for _, size := range settings.BestSizes {
		top := working
		if len(top) > size {
			top = top[:size]
		}
		best.subscription(fmt.Sprintf("best_%d", size), values(top))
		stats.Best[size] = len(top)
	}
	if err := best.commit(); err != nil {
		return stats, err
	}

	workingDir := newDir(filepath.Join(outputDir, "working"))
	workingDir.subscription("all", values(working))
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
	stats.Countries = len(allCountries)

	if domain.On(settings.CleanIP.Enabled) {
		clean := newDir(filepath.Join(outputDir, "clean_ip"))
		var cleanItems []Ranked
		perIP := map[string]*CleanEntry{}
		for _, item := range working {
			if !item.Clean {
				continue
			}
			cleanItems = append(cleanItems, item)
			entry := perIP[item.IP]
			if entry == nil {
				entry = &CleanEntry{IP: item.IP, Country: item.Country, ISP: item.IPInfo.ISP, Org: item.IPInfo.Org, AS: item.IPInfo.AS, Hosting: item.IPInfo.Hosting, LatencyMs: item.Latency, Score: item.Score, DNSBL: cleanZones}
				perIP[item.IP] = entry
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
			"definition":   "working (real connectivity test) + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com; hosting/datacenter IPs are allowed and reported",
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
		proxies := make([]clientfmt.Proxy, 0, limit)
		for _, item := range working {
			if len(proxies) >= limit {
				break
			}
			proxies = append(proxies, clientfmt.Proxy{Name: linkinfo.Remark(item.Country, item.Protocol, item.Latency), Info: item.Info})
		}
		clash, count := clientfmt.Clash(proxies)
		clashDir := newDir(filepath.Join(outputDir, "clash"))
		clashDir.files["best.yaml"] = clash
		if err := clashDir.commit(); err != nil {
			return stats, err
		}
		stats.ClashCount = count
		singbox, singCount, err := clientfmt.SingBox(proxies)
		if err != nil {
			return stats, err
		}
		singDir := newDir(filepath.Join(outputDir, "singbox"))
		singDir.files["best.json"] = append(singbox, '\n')
		if err := singDir.commit(); err != nil {
			return stats, err
		}
		stats.SingBoxSize = singCount
	}
	return stats, nil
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
