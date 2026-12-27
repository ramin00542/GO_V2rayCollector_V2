package quality

import (
	"net"
	"sort"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// Fast tier thresholds. Latency is the median measured through the tunnel
// from GitHub Actions servers outside Iran, so "fast" is relative to that
// vantage point, not a promise about speed inside Iran. With the working
// pool observed in December 2026 (about 2,300 configs, median latency
// about 430ms) a 250ms ceiling keeps roughly the fastest third eligible;
// the score floor additionally requires a stable test history, so a
// config that was fast once and flaky since does not qualify.
const (
	FastMaxLatencyMs = 250
	FastMinScore     = 0.55
)

// FastTop returns up to limit working configs at or under
// FastMaxLatencyMs with a quality Score of at least FastMinScore,
// lowest latency first. The second return value is how many working
// configs qualified in total.
func FastTop(working []Ranked, limit int) ([]Ranked, int) {
	eligible := make([]Ranked, 0, len(working))
	for _, item := range working {
		if item.Latency > 0 && item.Latency <= FastMaxLatencyMs && item.Score >= FastMinScore {
			eligible = append(eligible, item)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].Latency != eligible[j].Latency {
			return eligible[i].Latency < eligible[j].Latency
		}
		if eligible[i].Score != eligible[j].Score {
			return eligible[i].Score > eligible[j].Score
		}
		return eligible[i].Key < eligible[j].Key
	})
	total := len(eligible)
	if limit > 0 && len(eligible) > limit {
		eligible = eligible[:limit]
	}
	return eligible, total
}

// SecureEligible reports whether a config belongs in the "secure" tier:
// the subset of working configs whose transport gives the strongest
// confidentiality and server authentication available in this pool.
//
//   - allowInsecure / skip-cert-verify is always disqualifying: with
//     certificate verification off, anyone on the path can impersonate
//     the server, so the TLS layer authenticates nobody.
//   - Reality qualifies when it carries a public key and a domain SNI:
//     the handshake is authenticated by the Reality key pair and the
//     session keys give forward secrecy.
//   - Plain TLS qualifies when the SNI (or host header) is a domain, so
//     the certificate can actually be verified against a name. TLS to a
//     raw IP with no SNI cannot be meaningfully verified.
//   - Hysteria2 and TUIC are TLS 1.3 over QUIC by construction, so they
//     qualify when the certificate is verified and a domain name is
//     present to verify it against.
//   - Bare Shadowsocks and VMess without TLS are excluded even with an
//     AEAD cipher: they encrypt, but they do not authenticate the server
//     the way a verified TLS handshake does and they lack the forward
//     secrecy of a TLS 1.3 session.
//
// "Secure" here only describes the transport. These are free public
// configs: whoever runs the server still sees the traffic leaving it,
// exactly like any VPN provider, and no tier changes that.
func SecureEligible(info linkinfo.Info) bool {
	if info.Insecure {
		return false
	}
	security := strings.ToLower(info.Security)
	sni := strings.ToLower(strings.TrimSpace(info.SNI))
	if sni == "" {
		sni = strings.ToLower(strings.TrimSpace(info.HostHeader))
	}
	domainName := sni != "" && net.ParseIP(sni) == nil
	switch info.Protocol {
	case domain.ProtocolHysteria2, domain.ProtocolTUIC:
		// TLS 1.3 is built into QUIC; the link only has to name a domain
		// (SNI or server) whose certificate can be verified.
		server := strings.ToLower(strings.TrimSpace(info.Server))
		return domainName || (server != "" && net.ParseIP(server) == nil)
	}
	switch security {
	case "reality":
		return info.PublicKey != "" && domainName
	case "tls":
		return domainName
	}
	return false
}

// SecureTop returns up to limit working configs that pass SecureEligible,
// best quality Score first. The second return value is how many working
// configs qualified in total.
func SecureTop(working []Ranked, limit int) ([]Ranked, int) {
	eligible := make([]Ranked, 0, len(working))
	for _, item := range working {
		if SecureEligible(item.Info) {
			eligible = append(eligible, item)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].Score != eligible[j].Score {
			return eligible[i].Score > eligible[j].Score
		}
		if eligible[i].Latency != eligible[j].Latency {
			return eligible[i].Latency < eligible[j].Latency
		}
		return eligible[i].Key < eligible[j].Key
	})
	total := len(eligible)
	if limit > 0 && len(eligible) > limit {
		eligible = eligible[:limit]
	}
	return eligible, total
}
