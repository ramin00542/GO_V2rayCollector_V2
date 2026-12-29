package quality

import (
	"net"
	"sort"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// IranScore estimates how likely a working config is to stay reachable
// from inside Iran, scored 0-100 from the config's own properties only.
//
// This is an estimate, not a measurement: every connectivity test runs on
// GitHub Actions servers outside Iran and there is no in-Iran probe. The
// score encodes how Iranian filtering (DPI, SNI inspection, IP/port
// blocking) typically treats each shape of traffic:
//
//   - Reality with a well-known, legitimate SNI blends into real TLS to a
//     popular site and is the hardest to fingerprint: highest score.
//   - TLS behind a large CDN (Cloudflare-style domain fronting shapes:
//     domain host, WS/gRPC/XHTTP on 443) shares IPs with huge amounts of
//     legitimate traffic, so IP blocking is costly for the censor.
//   - Plain TLS to a raw IP or an unknown domain exposes an SNI that can
//     be allow-list filtered and an IP that can be blocked cheaply.
//   - Bare Shadowsocks/VMess on a random high port has no TLS camouflage
//     at all; its traffic shape is recognizable and the port is unusual.
//   - allowInsecure (skipped certificate verification) both weakens the
//     TLS fingerprint and signals a throwaway server: penalized.
//   - Standard web ports (443, then 8443/2053/2083/2087/2096) look like
//     ordinary HTTPS; random high ports stand out.
//
// Latency and stability from the (out-of-Iran) test only break ties via
// the quality Score in IranTop; they do not change IranScore itself.
func IranScore(info linkinfo.Info) int {
	score := 0
	security := strings.ToLower(info.Security)
	network := strings.ToLower(info.Network)
	if network == "" || network == "raw" {
		network = "tcp"
	}
	host := strings.ToLower(strings.TrimSpace(info.Server))
	sni := strings.ToLower(strings.TrimSpace(info.SNI))
	if sni == "" {
		sni = strings.ToLower(strings.TrimSpace(info.HostHeader))
	}
	hostIsIP := net.ParseIP(host) != nil

	// Camouflage: what the traffic looks like to DPI.
	switch {
	case security == "reality":
		score += 45
		if knownSNI(sni) {
			score += 20
		} else if sni != "" && !isIPString(sni) {
			score += 8
		}
	case security == "tls":
		score += 30
		switch {
		case cdnShaped(info, host, sni):
			score += 20
		case knownSNI(sni):
			score += 12
		case sni != "" && !isIPString(sni):
			score += 5
		}
	default: // none: no TLS camouflage
		switch info.Protocol {
		case domain.ProtocolHysteria2, domain.ProtocolTUIC:
			// QUIC over UDP with TLS 1.3 inside; UDP throttling hurts,
			// but the handshake itself is encrypted.
			score += 18
		case domain.ProtocolShadowsocks, domain.ProtocolVMess:
			score += 5
		default:
			score += 10
		}
	}

	// Transport shape.
	switch network {
	case "ws", "grpc", "xhttp", "httpupgrade", "h2":
		if security == "tls" || security == "reality" {
			score += 10 // looks like ordinary HTTPS to a web service
		}
	case "tcp":
		if security == "reality" {
			score += 5 // the canonical Reality shape
		}
	}

	// Port: standard HTTPS ports blend in, random high ports stand out.
	switch info.Port {
	case 443:
		score += 15
	case 8443, 2053, 2083, 2087, 2096:
		score += 8
	case 80, 8080:
		score += 2
	default:
		if info.Port > 10000 {
			score -= 5
		}
	}

	// A domain host can rotate IPs; a raw IP is one blocklist entry away
	// from dead, unless it hides behind a CDN-shaped SNI.
	if hostIsIP && security != "reality" && !cdnShaped(info, host, sni) {
		score -= 10
	}
	if info.Insecure {
		score -= 15
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score
}

func isIPString(s string) bool { return net.ParseIP(s) != nil }

// knownSNI reports whether the SNI is a large, legitimate domain whose
// blocking would cause collateral damage. Suffix match so subdomains of
// these count too.
func knownSNI(sni string) bool {
	for _, domain := range []string{
		"cloudflare.com", "google.com", "gstatic.com", "microsoft.com",
		"apple.com", "amazonaws.com", "cloudfront.net", "akamai.net",
		"yahoo.com", "bing.com", "ubuntu.com", "mozilla.org",
		"wikipedia.org", "github.com", "gitlab.com", "yandex.ru",
		"vk.com", "samsung.com", "adobe.com", "oracle.com",
	} {
		if sni == domain || strings.HasSuffix(sni, "."+domain) {
			return true
		}
	}
	return false
}

// cdnShaped reports whether the config has the shape of a CDN-fronted
// endpoint: TLS, a domain (not raw IP) as host or SNI, and a web-like
// transport on a web-like port. Without DNS resolution we cannot prove
// the domain is really behind a CDN, so this stays a shape heuristic.
func cdnShaped(info linkinfo.Info, host, sni string) bool {
	if strings.ToLower(info.Security) != "tls" {
		return false
	}
	domainHost := (host != "" && !isIPString(host)) || (sni != "" && !isIPString(sni))
	if !domainHost {
		return false
	}
	switch strings.ToLower(info.Network) {
	case "ws", "grpc", "xhttp", "httpupgrade", "h2":
	default:
		return false
	}
	switch info.Port {
	case 443, 8443, 2053, 2083, 2087, 2096:
		return true
	}
	return false
}

// IranThreshold is the minimum IranScore for the Iran tier. With the
// working pool observed in December 2026 (about 2,300 configs, mostly
// bare Shadowsocks and Reality) it keeps roughly the top third: every
// Reality config with a real SNI and every CDN-shaped TLS config, and
// none of the bare-protocol ones.
const IranThreshold = 60

// IranTop returns up to limit working configs at or above IranThreshold,
// best IranScore first, quality Score breaking ties, under the farm
// diversity caps. The second return value is how many working configs
// cleared the threshold in total.
func IranTop(working []Ranked, limit int) ([]Ranked, int) {
	eligible := make([]Ranked, 0, len(working))
	for _, item := range working {
		if IranScore(item.Info) >= IranThreshold {
			eligible = append(eligible, item)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		si, sj := IranScore(eligible[i].Info), IranScore(eligible[j].Info)
		if si != sj {
			return si > sj
		}
		if eligible[i].Score != eligible[j].Score {
			return eligible[i].Score > eligible[j].Score
		}
		if eligible[i].Latency != eligible[j].Latency {
			return eligible[i].Latency < eligible[j].Latency
		}
		return eligible[i].Key < eligible[j].Key
	})
	total := len(eligible)
	if limit > 0 {
		eligible = diverseTop(eligible, limit)
	}
	return eligible, total
}
