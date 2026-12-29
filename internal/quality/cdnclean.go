package quality

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/netip"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/cdnscan"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// CDNStats summarizes the Cloudflare clean-IP stage.
type CDNStats struct {
	Ran        bool
	RangesNote string // why the built-in range list was used, if it was
	Sampled    int
	Clean      int // IPs that completed the handshake and were kept
	Bases      int // working CDN-fronted configs used as templates
	Variants   int
	Working    int
	Duration   time.Duration
}

// CDNOptions are the replaceable parts of the stage (tests swap them).
type CDNOptions struct {
	Settings   domain.CDNCleanSettings
	Prober     Prober // nil: IPs only, no config variants
	Probers    int    // test concurrency
	HTTPClient *http.Client
	Scanner    *cdnscan.Scanner
	Rand       *rand.Rand
	Now        time.Time
}

// cdnTransports are transports that pass through a CDN.
var cdnTransports = map[string]bool{"ws": true, "grpc": true, "httpupgrade": true, "xhttp": true, "splithttp": true}

// cfHTTPSPorts are the HTTPS ports Cloudflare proxies.
var cfHTTPSPorts = map[int]bool{443: true, 2053: true, 2083: true, 2087: true, 2096: true, 8443: true}

// CDNBase reports whether a working config goes through Cloudflare and can
// be pointed at another edge IP: vless/vmess/trojan over a CDN transport
// with TLS on a Cloudflare HTTPS port, a domain to use as Host/SNI, and a
// server address inside the Cloudflare ranges.
func CDNBase(item Ranked, ranges []netip.Prefix) bool {
	info := item.Info
	switch info.Protocol {
	case domain.ProtocolVLESS, domain.ProtocolVMess, domain.ProtocolTrojan:
	default:
		return false
	}
	if !cdnTransports[info.Network] || info.Security != "tls" || !cfHTTPSPorts[info.Port] {
		return false
	}
	if info.HostIsIP() && info.HostHeader == "" && info.SNI == "" {
		return false
	}
	address := item.IP
	if info.HostIsIP() {
		address = info.Server
	}
	return address != "" && cdnscan.Contains(ranges, address)
}

// RunCDNClean scans Cloudflare IPs, rewrites the best CDN-fronted working
// configs to the fastest IPs, tests those variants and writes
// output/cdn_clean. It never touches the quality records.
func RunCDNClean(ctx context.Context, outputDir string, working []Ranked, opts CDNOptions) (CDNStats, error) {
	settings := opts.Settings
	started := time.Now()
	stats := CDNStats{Ran: true}
	rangesCtx, cancelRanges := context.WithTimeout(ctx, 10*time.Second)
	ranges, err := cdnscan.FetchRanges(rangesCtx, opts.HTTPClient, settings.RangesURL)
	cancelRanges()
	if err != nil {
		stats.RangesNote = "built-in Cloudflare range list used (" + err.Error() + ")"
	}
	rng := opts.Rand
	if rng == nil {
		rng = rand.New(rand.NewSource(opts.Now.UnixNano()))
	}
	sample := cdnscan.Sample(ranges, settings.SampleSize, rng)
	stats.Sampled = len(sample)
	scanner := opts.Scanner
	if scanner == nil {
		scanner = &cdnscan.Scanner{}
	}
	if scanner.SNI == "" {
		scanner.SNI = settings.SNI
	}
	if scanner.Port == 0 {
		scanner.Port = settings.Port
	}
	if scanner.Concurrency == 0 {
		scanner.Concurrency = settings.Concurrency
	}
	if scanner.Timeout == 0 {
		scanner.Timeout = time.Duration(settings.TimeoutMillis) * time.Millisecond
	}
	scanCtx, cancelScan := context.WithTimeout(ctx, time.Duration(settings.ScanSeconds)*time.Second)
	scanned := scanner.Scan(scanCtx, sample)
	cancelScan()
	// Strict: only IPs inside the official Cloudflare ranges may be
	// published as "Cloudflare clean", whatever the scanner returned.
	clean := scanned[:0]
	for _, result := range scanned {
		if cdnscan.Contains(ranges, result.IP) {
			clean = append(clean, result)
		}
	}
	if len(clean) > settings.KeepTop {
		clean = clean[:settings.KeepTop]
	}
	stats.Clean = len(clean)

	// Base configs: the best working CDN-fronted ones, one per CDN host.
	var bases []Ranked
	hosts := map[string]bool{}
	for _, item := range working {
		if len(bases) >= settings.MaxBaseConfigs {
			break
		}
		if !CDNBase(item, ranges) {
			continue
		}
		host := strings.ToLower(firstNonEmptyString(item.Info.SNI, item.Info.HostHeader, item.Info.Server))
		if hosts[host] {
			continue
		}
		hosts[host] = true
		bases = append(bases, item)
	}
	stats.Bases = len(bases)

	type variant struct {
		value    string
		info     linkinfo.Info
		ip       string
		protocol domain.Protocol
		latency  int
	}
	var variants []variant
	for _, base := range bases {
		for index := 0; index < len(clean) && index < settings.VariantsPerConfig; index++ {
			rewritten, err := linkinfo.WithAddress(base.Value, clean[index].IP)
			if err != nil {
				break
			}
			info, err := linkinfo.Parse(rewritten)
			if err != nil {
				break
			}
			variants = append(variants, variant{value: rewritten, info: info, ip: clean[index].IP, protocol: base.Protocol})
		}
	}
	stats.Variants = len(variants)

	var good []variant
	if opts.Prober != nil && len(variants) > 0 {
		testCtx, cancelTest := context.WithTimeout(ctx, time.Duration(settings.TestSeconds)*time.Second)
		workers := opts.Probers
		if workers <= 0 {
			workers = 8
		}
		jobs := make(chan int)
		var mu sync.Mutex
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for index := range jobs {
					outcome := opts.Prober.Probe(testCtx, variants[index].value, variants[index].info)
					if outcome.OK {
						mu.Lock()
						item := variants[index]
						item.latency = int(outcome.Latency / time.Millisecond)
						good = append(good, item)
						mu.Unlock()
					}
				}
			}()
		}
	feed:
		for index := range variants {
			select {
			case jobs <- index:
			case <-testCtx.Done():
				break feed
			}
		}
		close(jobs)
		wg.Wait()
		cancelTest()
	}
	sort.Slice(good, func(i, j int) bool {
		if good[i].latency != good[j].latency {
			return good[i].latency < good[j].latency
		}
		return good[i].value < good[j].value
	})
	stats.Working = len(good)

	dir := newDir(filepath.Join(outputDir, "cdn_clean"))
	ips := make([]string, 0, len(clean))
	for _, result := range clean {
		ips = append(ips, result.IP)
	}
	dir.lines("ips.txt", ips)
	configs := make([]string, 0, len(good))
	for _, item := range good {
		remark := "☁️ CF " + item.ip + " | " + linkinfo.ShortProtocol(item.protocol)
		if item.latency > 0 {
			remark += " | " + strconv.Itoa(item.latency) + "ms"
		}
		if renamed, err := linkinfo.Rename(item.value, remark); err == nil {
			configs = append(configs, renamed)
		} else {
			configs = append(configs, item.value)
		}
	}
	dir.subscription("configs", configs)
	document := map[string]any{
		"generated_at": opts.Now.UTC().Format(time.RFC3339),
		"definition":   fmt.Sprintf("random sample of %d Cloudflare IPv4 addresses; kept the %d fastest TCP+TLS handshakes to port %d with SNI %s", stats.Sampled, settings.KeepTop, settings.Port, settings.SNI),
		"note":         "Scanned from GitHub Actions servers outside Iran. The best clean IP depends on your ISP inside Iran: test a few from this list on your own connection.",
		"ranges_note":  stats.RangesNote,
		"ips":          clean,
		"base_configs": stats.Bases,
		"variants":     stats.Variants,
		"working":      stats.Working,
	}
	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return stats, err
	}
	dir.files["ips.json"] = append(encoded, '\n')
	stats.Duration = time.Since(started)
	return stats, dir.commit()
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
