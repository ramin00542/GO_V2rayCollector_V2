// Package clientfmt renders tested configs as Clash Meta (mihomo) YAML and
// sing-box JSON profiles with a manual selector and an automatic url-test
// group.
package clientfmt

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// ssMethod normalizes a shadowsocks cipher name to the spelling Clash Meta
// and sing-box accept, reporting false for ciphers they do not support.
func ssMethod(method string) (string, bool) {
	switch method {
	case "chacha20-poly1305":
		return "chacha20-ietf-poly1305", true
	case "xchacha20-poly1305":
		return "xchacha20-ietf-poly1305", true
	case "aes-128-gcm", "aes-192-gcm", "aes-256-gcm", "chacha20-ietf-poly1305", "xchacha20-ietf-poly1305",
		"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305",
		"aes-128-ctr", "aes-192-ctr", "aes-256-ctr", "aes-128-cfb", "aes-192-cfb", "aes-256-cfb",
		"rc4-md5", "chacha20-ietf", "xchacha20":
		return method, true
	}
	return "", false
}

// fingerprint returns a uTLS fingerprint both clients accept, or "".
func fingerprint(value string) string {
	switch value {
	case "chrome", "firefox", "edge", "safari", "360", "qq", "ios", "android", "random", "randomized":
		return value
	}
	return ""
}

// Proxy is a named config.
type Proxy struct {
	Name string
	Info linkinfo.Info
}

const (
	selectGroup   = "🚀 Select"
	autoGroup     = "⚡ Auto"
	fallbackGroup = "🛟 Fallback"
	balanceGroup  = "⚖️ Balance"
	testURL       = "https://www.gstatic.com/generate_204"
)

// directDomainSuffixes are sent DIRECT by every profile: Iranian sites
// (.ir) often refuse foreign IPs and gain nothing from a tunnel. Matching
// by domain needs no GeoIP/GeoSite database, which a client inside Iran
// may be unable to download on first start (a missing database makes
// mihomo refuse the whole profile).
var directDomainSuffixes = []string{"ir"}

// privateCIDRs never leave the device (LAN, loopback, CGNAT, link-local).
var privateCIDRs = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8", "100.64.0.0/10", "169.254.0.0/16"}

// UniqueNames makes proxy names unique by appending a counter.
func UniqueNames(proxies []Proxy) []Proxy {
	seen := map[string]int{}
	out := make([]Proxy, 0, len(proxies))
	for _, item := range proxies {
		name := item.Name
		if seen[name] > 0 {
			name = fmt.Sprintf("%s #%d", name, seen[item.Name]+1)
		}
		seen[item.Name]++
		item.Name = name
		out = append(out, item)
	}
	return out
}

// ClashProxy converts one config to a mihomo proxy mapping. ok is false
// for configs mihomo cannot express.
func ClashProxy(p Proxy) (map[string]any, bool) {
	i := p.Info
	m := map[string]any{"name": p.Name, "server": i.Server, "port": i.Port, "udp": true}
	switch i.Protocol {
	case domain.ProtocolVLESS:
		m["type"] = "vless"
		m["uuid"] = i.UUID
		if i.Flow != "" {
			m["flow"] = i.Flow
		}
	case domain.ProtocolVMess:
		m["type"] = "vmess"
		m["uuid"] = i.UUID
		m["alterId"] = i.AlterID
		m["cipher"] = i.VMessCipher
	case domain.ProtocolTrojan:
		m["type"] = "trojan"
		m["password"] = i.Password
	case domain.ProtocolShadowsocks:
		if i.Plugin != "" {
			return nil, false
		}
		method, ok := ssMethod(i.Method)
		if !ok {
			return nil, false
		}
		m["type"] = "ss"
		m["cipher"] = method
		m["password"] = i.Password
		return m, true
	case domain.ProtocolHysteria2:
		m["type"] = "hysteria2"
		m["password"] = i.Password
		if i.Obfs != "" {
			if i.Obfs != "salamander" {
				return nil, false
			}
			m["obfs"] = "salamander"
			m["obfs-password"] = i.ObfsPassword
		}
		quicClashTLS(m, i, nil)
		return m, true
	case domain.ProtocolTUIC:
		if i.UUID == "" || i.Password == "" {
			return nil, false // TUIC v4 token links are not supported
		}
		m["type"] = "tuic"
		m["uuid"] = i.UUID
		m["password"] = i.Password
		if cc := tuicCongestion(i.Congestion); cc != "" {
			m["congestion-controller"] = cc
		}
		quicClashTLS(m, i, []string{"h3"})
		return m, true
	default:
		return nil, false
	}
	switch i.Security {
	case "tls":
		m["tls"] = true
		if sni := firstNonEmpty(i.SNI, i.HostHeader); sni != "" {
			if i.Protocol == domain.ProtocolTrojan {
				m["sni"] = sni
			} else {
				m["servername"] = sni
			}
		}
		if len(i.ALPN) > 0 {
			m["alpn"] = i.ALPN
		}
		if fp := fingerprint(i.Fingerprint); fp != "" {
			m["client-fingerprint"] = fp
		}
	case "reality":
		m["tls"] = true
		if i.Protocol == domain.ProtocolTrojan {
			m["sni"] = i.SNI
		} else {
			m["servername"] = i.SNI
		}
		m["client-fingerprint"] = orDefault(fingerprint(i.Fingerprint), "chrome")
		m["reality-opts"] = map[string]any{"public-key": i.PublicKey, "short-id": i.ShortID}
	case "", "none":
		if i.Protocol == domain.ProtocolTrojan {
			return nil, false
		}
	default:
		return nil, false
	}
	switch i.Network {
	case "", "tcp":
		if i.HeaderType == "http" {
			return nil, false
		}
		m["network"] = "tcp"
	case "ws":
		m["network"] = "ws"
		ws := map[string]any{"path": orDefault(i.Path, "/")}
		if i.HostHeader != "" {
			ws["headers"] = map[string]any{"Host": i.HostHeader}
		}
		m["ws-opts"] = ws
	case "httpupgrade":
		m["network"] = "ws"
		ws := map[string]any{"path": orDefault(i.Path, "/"), "v2ray-http-upgrade": true}
		if i.HostHeader != "" {
			ws["headers"] = map[string]any{"Host": i.HostHeader}
		}
		m["ws-opts"] = ws
	case "grpc":
		m["network"] = "grpc"
		m["grpc-opts"] = map[string]any{"grpc-service-name": i.ServiceName}
	default:
		return nil, false
	}
	return m, true
}

// Clash renders a mihomo profile. Every scalar is emitted as a JSON value,
// which is valid YAML, so names with emoji or punctuation stay safe.
func Clash(proxies []Proxy) ([]byte, int) {
	proxies = UniqueNames(proxies)
	var b strings.Builder
	b.WriteString("# Generated by v2collector - tested configs, refreshed automatically.\n")
	b.WriteString("mixed-port: 7890\nallow-lan: false\nmode: rule\nlog-level: warning\n\nproxies:\n")
	names := []string{}
	for _, item := range proxies {
		mapping, ok := ClashProxy(item)
		if !ok {
			continue
		}
		b.WriteString("  - ")
		writeFlowMapping(&b, mapping)
		b.WriteString("\n")
		names = append(names, item.Name)
	}
	if len(names) == 0 {
		b.WriteString("  []\n")
	}
	members := func() {
		if len(names) == 0 {
			b.WriteString("      - DIRECT\n")
		}
		for _, name := range names {
			b.WriteString("      - " + quote(name) + "\n")
		}
	}
	// Select (manual) offers the three automatic strategies first:
	// Auto picks the lowest delay, Fallback keeps the first one that
	// answers (fewer switches mid-session), Balance spreads connections
	// with a sticky hash per destination.
	b.WriteString("\nproxy-groups:\n")
	b.WriteString("  - name: " + quote(selectGroup) + "\n    type: select\n    proxies:\n")
	for _, group := range []string{autoGroup, fallbackGroup, balanceGroup} {
		b.WriteString("      - " + quote(group) + "\n")
	}
	for _, name := range names {
		b.WriteString("      - " + quote(name) + "\n")
	}
	b.WriteString("  - name: " + quote(autoGroup) + "\n    type: url-test\n    url: " + quote(testURL) + "\n    interval: 300\n    tolerance: 50\n    lazy: true\n    proxies:\n")
	members()
	b.WriteString("  - name: " + quote(fallbackGroup) + "\n    type: fallback\n    url: " + quote(testURL) + "\n    interval: 300\n    lazy: true\n    proxies:\n")
	members()
	b.WriteString("  - name: " + quote(balanceGroup) + "\n    type: load-balance\n    strategy: consistent-hashing\n    url: " + quote(testURL) + "\n    interval: 300\n    lazy: true\n    proxies:\n")
	members()
	b.WriteString("\nrules:\n")
	for _, cidr := range privateCIDRs {
		b.WriteString("  - " + quote("IP-CIDR,"+cidr+",DIRECT,no-resolve") + "\n")
	}
	for _, suffix := range directDomainSuffixes {
		b.WriteString("  - " + quote("DOMAIN-SUFFIX,"+suffix+",DIRECT") + "\n")
	}
	b.WriteString("  - " + quote("MATCH,"+selectGroup) + "\n")
	return []byte(b.String()), len(names)
}

// writeFlowMapping writes a mapping as a YAML flow mapping with sorted keys
// (JSON objects are valid YAML flow mappings).
func writeFlowMapping(b *strings.Builder, mapping map[string]any) {
	encoded, _ := json.Marshal(mapping) // json.Marshal sorts map keys
	b.Write(encoded)
}

func quote(value string) string { return strconv.Quote(value) }

// SingBoxOutbound converts one config to a sing-box outbound.
func SingBoxOutbound(p Proxy) (map[string]any, bool) {
	i := p.Info
	out := map[string]any{"tag": p.Name, "server": i.Server, "server_port": i.Port}
	switch i.Protocol {
	case domain.ProtocolVLESS:
		out["type"] = "vless"
		out["uuid"] = i.UUID
		switch {
		case i.Flow == "":
		case strings.HasPrefix(i.Flow, "xtls-rprx-vision"):
			// sing-box only knows the base vision flow.
			out["flow"] = "xtls-rprx-vision"
		default:
			return nil, false
		}
	case domain.ProtocolVMess:
		out["type"] = "vmess"
		out["uuid"] = i.UUID
		out["security"] = i.VMessCipher
		out["alter_id"] = i.AlterID
	case domain.ProtocolTrojan:
		out["type"] = "trojan"
		out["password"] = i.Password
	case domain.ProtocolShadowsocks:
		if i.Plugin != "" {
			return nil, false
		}
		method, ok := ssMethod(i.Method)
		if !ok {
			return nil, false
		}
		out["type"] = "shadowsocks"
		out["method"] = method
		out["password"] = i.Password
		return out, true
	case domain.ProtocolHysteria2:
		out["type"] = "hysteria2"
		out["password"] = i.Password
		if i.Obfs != "" {
			if i.Obfs != "salamander" {
				return nil, false
			}
			out["obfs"] = map[string]any{"type": "salamander", "password": i.ObfsPassword}
		}
		out["tls"] = quicSingBoxTLS(i, nil)
		return out, true
	case domain.ProtocolTUIC:
		if i.UUID == "" || i.Password == "" {
			return nil, false
		}
		out["type"] = "tuic"
		out["uuid"] = i.UUID
		out["password"] = i.Password
		if cc := tuicCongestion(i.Congestion); cc != "" {
			out["congestion_control"] = cc
		}
		out["tls"] = quicSingBoxTLS(i, []string{"h3"})
		return out, true
	default:
		return nil, false
	}
	switch i.Security {
	case "tls":
		tls := map[string]any{"enabled": true, "server_name": firstNonEmpty(i.SNI, i.HostHeader, i.Server)}
		if len(i.ALPN) > 0 {
			tls["alpn"] = i.ALPN
		}
		if fp := fingerprint(i.Fingerprint); fp != "" {
			tls["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
		}
		out["tls"] = tls
	case "reality":
		out["tls"] = map[string]any{
			"enabled": true, "server_name": i.SNI,
			"utls":    map[string]any{"enabled": true, "fingerprint": orDefault(fingerprint(i.Fingerprint), "chrome")},
			"reality": map[string]any{"enabled": true, "public_key": i.PublicKey, "short_id": i.ShortID},
		}
	case "", "none":
		if i.Protocol == domain.ProtocolTrojan {
			return nil, false
		}
	default:
		return nil, false
	}
	switch i.Network {
	case "", "tcp":
		if i.HeaderType == "http" {
			return nil, false
		}
	case "ws":
		transport := map[string]any{"type": "ws", "path": orDefault(i.Path, "/")}
		if i.HostHeader != "" {
			transport["headers"] = map[string]any{"Host": i.HostHeader}
		}
		out["transport"] = transport
	case "httpupgrade":
		transport := map[string]any{"type": "httpupgrade", "path": orDefault(i.Path, "/")}
		if i.HostHeader != "" {
			transport["host"] = i.HostHeader
		}
		out["transport"] = transport
	case "grpc":
		out["transport"] = map[string]any{"type": "grpc", "service_name": i.ServiceName}
	default:
		return nil, false
	}
	return out, true
}

// SingBox renders a sing-box profile with a local mixed inbound.
func SingBox(proxies []Proxy) ([]byte, int, error) {
	proxies = UniqueNames(proxies)
	outbounds := []any{}
	tags := []string{}
	for _, item := range proxies {
		outbound, ok := SingBoxOutbound(item)
		if !ok {
			continue
		}
		outbounds = append(outbounds, outbound)
		tags = append(tags, item.Name)
	}
	selectTargets := append([]string{"auto"}, tags...)
	autoTargets := tags
	if len(autoTargets) == 0 {
		autoTargets = []string{"direct"}
	}
	groups := []any{
		map[string]any{"type": "selector", "tag": "select", "outbounds": selectTargets, "default": "auto"},
		map[string]any{"type": "urltest", "tag": "auto", "outbounds": autoTargets, "url": testURL, "interval": "5m", "tolerance": 50},
	}
	all := append(groups, outbounds...)
	all = append(all, map[string]any{"type": "direct", "tag": "direct"})
	profile := map[string]any{
		"log":       map[string]any{"level": "warn"},
		"inbounds":  []any{map[string]any{"type": "mixed", "tag": "mixed-in", "listen": "127.0.0.1", "listen_port": 2080}},
		"outbounds": all,
		// Sniff first so domain rules see the name of a connection that
		// arrived by IP, then keep private ranges and Iranian (.ir)
		// sites direct; no rule set or GeoIP download is needed.
		"route": map[string]any{
			"rules": []any{
				map[string]any{"action": "sniff"},
				map[string]any{"ip_is_private": true, "outbound": "direct"},
				map[string]any{"domain_suffix": directDomainSuffixes, "outbound": "direct"},
			},
			"final": "select",
		},
	}
	encoded, err := json.MarshalIndent(profile, "", "  ")
	return encoded, len(tags), err
}

func orDefault(value, def string) string {
	if strings.TrimSpace(value) == "" {
		return def
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// quicSingBoxTLS is the TLS block of a QUIC based (Hysteria2, TUIC) outbound.
// These servers very often use self-signed certificates, so the link's
// insecure flag is kept.
func quicSingBoxTLS(i linkinfo.Info, defaultALPN []string) map[string]any {
	tls := map[string]any{"enabled": true, "server_name": firstNonEmpty(i.SNI, i.Server)}
	if i.Insecure {
		tls["insecure"] = true
	}
	alpn := i.ALPN
	if len(alpn) == 0 {
		alpn = defaultALPN
	}
	if len(alpn) > 0 {
		tls["alpn"] = alpn
	}
	return tls
}

func quicClashTLS(m map[string]any, i linkinfo.Info, defaultALPN []string) {
	if sni := firstNonEmpty(i.SNI); sni != "" {
		m["sni"] = sni
	}
	if i.Insecure {
		m["skip-cert-verify"] = true
	}
	alpn := i.ALPN
	if len(alpn) == 0 {
		alpn = defaultALPN
	}
	if len(alpn) > 0 {
		m["alpn"] = alpn
	}
}

// tuicCongestion maps a link's congestion control to the values clients
// accept ("" keeps the client default).
func tuicCongestion(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "bbr":
		return "bbr"
	case "cubic":
		return "cubic"
	case "new_reno", "newreno", "new-reno":
		return "new_reno"
	}
	return ""
}
