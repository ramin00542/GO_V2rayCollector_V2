package quality

import (
	"math"
	"net"
	"sort"
	"strconv"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// RankScore is the ordering score for the curated outputs (best, light,
// top.json and the working list). The measured quality Score alone only
// knows success rate, latency from GitHub's servers outside Iran and
// freshness, so a bare Shadowsocks farm on raw IPs and a random high
// port — fast from the US, trivially filtered inside Iran — used to
// outrank every Reality/CDN config. RankScore therefore weights the
// config's shape (IranScore: Reality/TLS camouflage, CDN shape, port
// 443, domain host) at 55% and the measured quality at 45%, so shape
// decides between working configs and US latency is only a tie-breaker
// inside the quality half.
func RankScore(item Ranked) float64 {
	shape := float64(IranScore(item.Info)) / 100
	return math.Round((0.55*shape+0.45*clamp(item.Score, 0, 1))*10000) / 10000
}

// FastRankScore orders the fast tier. Eligibility still requires a low
// measured latency and a stable history (see FastTop), but inside that
// pool the order is shape first, then measured quality, then latency:
// the fastest bare-Shadowsocks farm entry no longer beats a slightly
// slower Reality config on port 443.
func FastRankScore(item Ranked) float64 {
	shape := float64(IranScore(item.Info)) / 100
	latency := clamp(1-float64(item.Latency)/300, 0, 1)
	return math.Round((0.45*shape+0.35*clamp(item.Score, 0, 1)+0.20*latency)*10000) / 10000
}

// sortRanked orders working configs best-first by RankScore, measured
// quality and latency breaking ties.
func sortRanked(items []Ranked) {
	sort.SliceStable(items, func(i, j int) bool {
		if a, b := RankScore(items[i]), RankScore(items[j]); a != b {
			return a > b
		}
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		if items[i].Latency != items[j].Latency {
			return items[i].Latency < items[j].Latency
		}
		return items[i].Key < items[j].Key
	})
}

// Farm diversity caps for one curated list. A single operator running
// hundreds of near-identical endpoints (one /24, one port+provider, or
// one shared credential on one port) must not fill the list: those
// entries fail together when the range, port or credential is blocked.
// Caps scale with the list size; the standard web ports get a looser
// provider cap because many unrelated CDN-fronted configs legitimately
// share one large provider (e.g. Cloudflare) on 443.
func subnetCap(size int) int { return max(2, int(math.Ceil(0.03*float64(size)))) }
func providerCap(size, port int) int {
	if port == 443 || port == 8443 || port == 2053 || port == 2083 || port == 2087 || port == 2096 {
		return max(2, int(math.Ceil(0.10*float64(size))))
	}
	return max(2, int(math.Ceil(0.03*float64(size))))
}
func credentialCap(size int) int { return max(2, int(math.Ceil(0.03*float64(size)))) }

// diversityTracker counts how many chosen items share each farm key.
type diversityTracker struct {
	size        int
	subnets     map[string]int
	providers   map[string]int
	credentials map[string]int
}

func newDiversityTracker(size int) *diversityTracker {
	return &diversityTracker{
		size:        size,
		subnets:     map[string]int{},
		providers:   map[string]int{},
		credentials: map[string]int{},
	}
}

// canTake reports whether item fits the caps at the given relaxation
// level: 0 enforces every cap, 1 drops the port+provider cap, 2 also
// drops the /24 cap and 3 drops the shared-credential cap too.
// Relaxation only happens when the stricter pass cannot fill the list,
// so a list is never shorter than the pool allows.
func (d *diversityTracker) canTake(item Ranked, relax int) bool {
	if relax < 2 {
		if key := subnetKey(item); key != "" && d.subnets[key] >= subnetCap(d.size) {
			return false
		}
	}
	if relax < 1 {
		if key := providerKey(item); key != "" && d.providers[key] >= providerCap(d.size, item.Info.Port) {
			return false
		}
	}
	if relax < 3 {
		if key := credentialKey(item); key != "" && d.credentials[key] >= credentialCap(d.size) {
			return false
		}
	}
	return true
}

func (d *diversityTracker) take(item Ranked) {
	if key := subnetKey(item); key != "" {
		d.subnets[key]++
	}
	if key := providerKey(item); key != "" {
		d.providers[key]++
	}
	if key := credentialKey(item); key != "" {
		d.credentials[key]++
	}
}

// diverseTop picks up to size items from ranked (best-first), skipping
// farm duplicates over the caps and backfilling from later items; the
// caps relax only if the list would otherwise come up short. The
// result keeps the ranked order.
func diverseTop(ranked []Ranked, size int) []Ranked {
	if size <= 0 {
		return nil
	}
	if len(ranked) <= size {
		return append([]Ranked(nil), ranked...)
	}
	chosen := make([]bool, len(ranked))
	tracker := newDiversityTracker(size)
	total := 0
	for relax := 0; relax <= 3 && total < size; relax++ {
		for index, item := range ranked {
			if total >= size {
				break
			}
			if !chosen[index] && tracker.canTake(item, relax) {
				chosen[index] = true
				tracker.take(item)
				total++
			}
		}
	}
	out := make([]Ranked, 0, total)
	for index, item := range ranked {
		if chosen[index] {
			out = append(out, item)
		}
	}
	return out
}

// subnetKey is the /24 (IPv4) or /64 (IPv6) of the server address: the
// resolved IP when known, else a literal-IP host.
func subnetKey(item Ranked) string {
	for _, candidate := range []string{item.IP, strings.Trim(item.Info.Server, "[]")} {
		ip := net.ParseIP(strings.TrimSpace(candidate))
		if ip == nil {
			continue
		}
		if v4 := ip.To4(); v4 != nil {
			return "v4:" + strconv.Itoa(int(v4[0])) + "." + strconv.Itoa(int(v4[1])) + "." + strconv.Itoa(int(v4[2])) + ".0/24"
		}
		return "v6:" + ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
	}
	return ""
}

// providerKey identifies one operator on one port: the AS/Org/ISP from
// GeoIP when known, else the registrable domain of a domain host. Raw
// IPs without GeoIP data have no provider key; the /24 and credential
// caps still bound those farms.
func providerKey(item Ranked) string {
	provider := ""
	if item.IPInfo != nil {
		for _, candidate := range []string{item.IPInfo.AS, item.IPInfo.Org, item.IPInfo.ISP} {
			if strings.TrimSpace(candidate) != "" {
				provider = strings.ToLower(strings.TrimSpace(candidate))
				break
			}
		}
	}
	if provider == "" && !item.Info.HostIsIP() {
		host := strings.ToLower(strings.TrimSpace(item.Info.Server))
		if parts := strings.Split(host, "."); len(parts) >= 2 {
			provider = strings.Join(parts[len(parts)-2:], ".")
		}
	}
	if provider == "" {
		return ""
	}
	return provider + "|" + strconv.Itoa(item.Info.Port)
}

// credentialKey identifies one shared account credential on one port
// (the Shadowsocks farm shape: hundreds of IPs, one password, one
// port). The credential itself is only a map key, never published.
func credentialKey(item Ranked) string {
	credential := item.Info.UUID
	switch item.Info.Protocol {
	case domain.ProtocolShadowsocks:
		credential = item.Info.Method + ":" + item.Info.Password
	case domain.ProtocolTrojan, domain.ProtocolHysteria2:
		credential = item.Info.Password
	case domain.ProtocolTUIC:
		credential = item.Info.UUID + ":" + item.Info.Password
	}
	if strings.Trim(credential, ":") == "" {
		return ""
	}
	return string(item.Info.Protocol) + "|" + strconv.Itoa(item.Info.Port) + "|" + credential
}

// ShapeStats describes the config-shape mix of one curated list, so
// the quality report can show whether the ranking actually favours
// Iran-reachable shapes.
type ShapeStats struct {
	Total   int
	Reality int
	Port443 int
	RawIP   int
}

func shapeStats(items []Ranked) ShapeStats {
	stats := ShapeStats{Total: len(items)}
	for _, item := range items {
		if strings.EqualFold(item.Info.Security, "reality") {
			stats.Reality++
		}
		if item.Info.Port == 443 {
			stats.Port443++
		}
		if item.Info.HostIsIP() {
			stats.RawIP++
		}
	}
	return stats
}
