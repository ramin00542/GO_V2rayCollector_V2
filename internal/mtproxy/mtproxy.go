// Package mtproxy extracts, validates and live-tests Telegram MTProto
// proxy links (tg://proxy and t.me/proxy) found in public sources.
package mtproxy

import (
	"encoding/hex"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// PublicLists are public MTProto proxy lists maintained and verified by
// their authors; every entry is still live-tested here before publishing.
var PublicLists = []string{
	"https://raw.githubusercontent.com/0xRadikal/Free-Telegram-Proxy/main/top100.txt",
	"https://zakky8.github.io/mtproto-proxy-pro/all_proxies.txt",
}

// linkPattern matches proxy links in raw text or HTML. The query part is
// captured loosely and parsed properly afterwards.
var linkPattern = regexp.MustCompile(`(?i)(?:tg://proxy|https?://(?:t|telegram)\.me/proxy)\?[^\s"'<>\)\]]+`)

// Extract finds valid, de-duplicated MTProto proxies in text.
func Extract(text, source string) []domain.MTProxy {
	seen := map[string]bool{}
	var out []domain.MTProxy
	for _, raw := range linkPattern.FindAllString(text, -1) {
		raw = strings.ReplaceAll(raw, "&amp;", "&")
		proxy, ok := Parse(raw)
		if !ok {
			continue
		}
		proxy.Source = source
		if seen[proxy.Key()] {
			continue
		}
		seen[proxy.Key()] = true
		out = append(out, proxy)
	}
	return out
}

// Parse validates one proxy link.
func Parse(raw string) (domain.MTProxy, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return domain.MTProxy{}, false
	}
	q := u.Query()
	server := strings.ToLower(strings.TrimSpace(q.Get("server")))
	port, err := strconv.Atoi(strings.TrimSpace(q.Get("port")))
	secret := strings.ToLower(strings.TrimSpace(q.Get("secret")))
	if err != nil || port < 1 || port > 65535 || !validServer(server) || !validSecret(secret) {
		return domain.MTProxy{}, false
	}
	return domain.MTProxy{Server: server, Port: port, Secret: secret}, true
}

func validServer(server string) bool {
	if server == "" || len(server) > 253 || strings.ContainsAny(server, " /\\@") {
		return false
	}
	if ip := net.ParseIP(server); ip != nil {
		return IsPublicIP(ip)
	}
	// A hostname: labels of letters, digits and hyphens, with a dot.
	if !strings.Contains(server, ".") {
		return false
	}
	for _, label := range strings.Split(server, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

// validSecret accepts the three MTProto secret shapes, all hex:
// 32 chars (plain), "dd"+32 (padded intermediate) and
// "ee"+32+hex(domain) (fake TLS).
func validSecret(secret string) bool {
	if _, err := hex.DecodeString(secret); err != nil {
		return false
	}
	switch {
	case len(secret) == 32:
		return true
	case len(secret) == 34 && strings.HasPrefix(secret, "dd"):
		return true
	case strings.HasPrefix(secret, "ee") && len(secret) > 34:
		domainBytes, err := hex.DecodeString(secret[34:])
		return err == nil && validServer(string(domainBytes))
	}
	return false
}

// SecretParts splits a secret into its 16 key bytes, transport kind and,
// for fake TLS, the camouflage domain.
func SecretParts(secret string) (key []byte, padded bool, fakeTLSDomain string, ok bool) {
	secret = strings.ToLower(secret)
	if !validSecret(secret) {
		return nil, false, "", false
	}
	switch {
	case strings.HasPrefix(secret, "ee") && len(secret) > 34:
		key, _ = hex.DecodeString(secret[2:34])
		domainBytes, _ := hex.DecodeString(secret[34:])
		return key, false, string(domainBytes), true
	case strings.HasPrefix(secret, "dd") && len(secret) == 34:
		key, _ = hex.DecodeString(secret[2:])
		return key, true, "", true
	default:
		key, _ = hex.DecodeString(secret)
		return key, false, "", true
	}
}

// Link is the clickable t.me/proxy URL for a proxy.
func Link(p domain.MTProxy) string {
	q := url.Values{}
	q.Set("server", p.Server)
	q.Set("port", strconv.Itoa(p.Port))
	q.Set("secret", p.Secret)
	return "https://t.me/proxy?" + q.Encode()
}

// Dedupe merges proxy lists keeping the first source seen.
func Dedupe(lists ...[]domain.MTProxy) []domain.MTProxy {
	seen := map[string]bool{}
	var out []domain.MTProxy
	for _, list := range lists {
		for _, p := range list {
			if seen[p.Key()] {
				continue
			}
			seen[p.Key()] = true
			out = append(out, p)
		}
	}
	// First-seen order is kept: callers list their most trusted sources
	// first, and the per-run test cap then spends itself on those.
	return out
}

// IsPublicIP reports whether ip is a routable public address. Proxy links
// come from public posts, so private, loopback, link-local, multicast,
// documentation and CGNAT addresses are refused (SSRF guard).
func IsPublicIP(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() || ip.IsInterfaceLocalMulticast() {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		switch {
		case v4[0] == 100 && v4[1]&0xc0 == 0x40: // 100.64.0.0/10 CGNAT
			return false
		case v4[0] == 192 && v4[1] == 0 && v4[2] == 0: // 192.0.0.0/24
			return false
		case v4[0] == 192 && v4[1] == 0 && v4[2] == 2: // TEST-NET-1
			return false
		case v4[0] == 198 && v4[1] == 51 && v4[2] == 100: // TEST-NET-2
			return false
		case v4[0] == 203 && v4[1] == 0 && v4[2] == 113: // TEST-NET-3
			return false
		case v4[0] == 198 && v4[1]&0xfe == 18: // benchmarking
			return false
		case v4[0] >= 240: // reserved
			return false
		}
	}
	return true
}
