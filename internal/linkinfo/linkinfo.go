// Package linkinfo decodes proxy share links (vless, vmess, trojan, ss,
// hysteria2, tuic) into one normalized structure. The structure drives smart
// de-duplication, remark renaming and conversion into Xray, Clash Meta and
// sing-box configurations.
package linkinfo

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// Info is the normalized content of a share link.
type Info struct {
	Protocol domain.Protocol
	Server   string
	Port     int

	UUID        string // vless, vmess, tuic
	Password    string // trojan, ss, hysteria2, tuic
	Method      string // ss cipher
	Plugin      string // ss plugin (not testable)
	AlterID     int
	VMessCipher string
	Flow        string

	Network     string // tcp, ws, grpc, httpupgrade, xhttp, kcp, h2, quic
	Path        string
	HostHeader  string
	ServiceName string
	HeaderType  string
	Mode        string
	Seed        string

	Security    string // none, tls, reality
	SNI         string
	ALPN        []string
	Fingerprint string
	PublicKey   string
	ShortID     string
	SpiderX     string
	Insecure    bool

	Obfs         string
	ObfsPassword string
	Congestion   string

	Remark string
}

// Parse decodes a share link.
func Parse(raw string) (Info, error) {
	raw = strings.TrimSpace(raw)
	scheme, _, ok := strings.Cut(raw, "://")
	if !ok {
		return Info{}, fmt.Errorf("not a share link")
	}
	switch strings.ToLower(scheme) {
	case "vmess":
		return parseVMess(raw)
	case "vless":
		return parseStandard(raw, domain.ProtocolVLESS)
	case "trojan":
		return parseStandard(raw, domain.ProtocolTrojan)
	case "ss":
		return parseShadowsocks(raw)
	case "hysteria2", "hy2":
		return parseStandard(raw, domain.ProtocolHysteria2)
	case "tuic":
		return parseStandard(raw, domain.ProtocolTUIC)
	default:
		return Info{}, fmt.Errorf("unsupported scheme %q", scheme)
	}
}

func parseStandard(raw string, protocol domain.Protocol) (Info, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return Info{}, fmt.Errorf("parse link: %w", err)
	}
	info := Info{Protocol: protocol, Server: strings.ToLower(u.Hostname()), Remark: u.Fragment}
	if info.Server == "" {
		return Info{}, fmt.Errorf("missing host")
	}
	info.Port, err = parsePort(u.Port(), 443)
	if err != nil {
		return Info{}, err
	}
	q := u.Query()
	get := func(keys ...string) string {
		for _, key := range keys {
			if value := strings.TrimSpace(q.Get(key)); value != "" {
				return value
			}
		}
		return ""
	}
	user := ""
	pass := ""
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
	}
	switch protocol {
	case domain.ProtocolVLESS:
		info.UUID = strings.ToLower(user)
		info.Security = strings.ToLower(get("security"))
		if info.Security == "" {
			info.Security = "none"
		}
	case domain.ProtocolTrojan:
		info.Password = user
		info.Security = strings.ToLower(get("security"))
		if info.Security == "" {
			info.Security = "tls"
		}
	case domain.ProtocolHysteria2:
		info.Password = user
		if pass != "" {
			info.Password = user + ":" + pass
		}
		if info.Password == "" {
			info.Password = get("auth", "password")
		}
		info.Security = "tls"
		info.Obfs = get("obfs")
		info.ObfsPassword = get("obfs-password")
	case domain.ProtocolTUIC:
		info.UUID = strings.ToLower(user)
		info.Password = pass
		info.Security = "tls"
		info.Congestion = get("congestion_control", "congestion")
	}
	if info.UUID == "" && info.Password == "" {
		return Info{}, fmt.Errorf("missing credential")
	}
	switch info.Security {
	case "false", "0", "off":
		info.Security = "none"
	}
	info.Network = strings.ToLower(get("type", "network"))
	if info.Network == "" {
		info.Network = "tcp"
	}
	if info.Network == "raw" {
		info.Network = "tcp"
	}
	info.Path = get("path")
	info.HostHeader = get("host")
	info.ServiceName = get("serviceName", "servicename")
	if info.Network == "grpc" && info.ServiceName == "" {
		info.ServiceName = strings.TrimPrefix(info.Path, "/")
	}
	info.HeaderType = strings.ToLower(get("headerType", "headertype"))
	info.Mode = get("mode")
	info.Seed = get("seed")
	info.Flow = get("flow")
	info.SNI = strings.ToLower(get("sni", "peer", "serverName"))
	info.ALPN = splitList(get("alpn"))
	info.Fingerprint = strings.ToLower(get("fp", "fingerprint"))
	info.PublicKey = get("pbk", "publicKey")
	info.ShortID = get("sid", "shortId")
	info.SpiderX = get("spx", "spiderX")
	info.Insecure = truthy(get("allowInsecure", "insecure", "allow_insecure"))
	return info, nil
}

func parseVMess(raw string) (Info, error) {
	payload := raw[strings.Index(raw, "://")+3:]
	if i := strings.IndexAny(payload, "#?"); i >= 0 {
		payload = payload[:i]
	}
	decoded, err := DecodeBase64(payload)
	if err != nil {
		return Info{}, fmt.Errorf("vmess base64: %w", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(decoded, &fields); err != nil {
		return Info{}, fmt.Errorf("vmess json: %w", err)
	}
	str := func(key string) string { return strings.TrimSpace(anyString(fields[key])) }
	info := Info{Protocol: domain.ProtocolVMess, Server: strings.ToLower(str("add")), UUID: strings.ToLower(str("id")), Remark: str("ps")}
	if info.Server == "" || info.UUID == "" {
		return Info{}, fmt.Errorf("vmess missing address or id")
	}
	info.Port, err = parsePort(str("port"), 0)
	if err != nil {
		return Info{}, err
	}
	info.AlterID, _ = strconv.Atoi(str("aid"))
	info.VMessCipher = strings.ToLower(str("scy"))
	if info.VMessCipher == "" {
		info.VMessCipher = "auto"
	}
	info.Network = strings.ToLower(str("net"))
	if info.Network == "" || info.Network == "raw" {
		info.Network = "tcp"
	}
	info.HeaderType = strings.ToLower(str("type"))
	if info.HeaderType == "none" {
		info.HeaderType = ""
	}
	info.HostHeader = str("host")
	info.Path = str("path")
	if info.Network == "grpc" {
		info.ServiceName = strings.TrimPrefix(info.Path, "/")
		info.Mode = info.HeaderType
		info.HeaderType = ""
	}
	if info.Network == "kcp" || info.Network == "mkcp" {
		info.Seed = info.Path
		info.Path = ""
	}
	info.Security = strings.ToLower(str("tls"))
	if info.Security == "" {
		info.Security = "none"
	}
	info.SNI = strings.ToLower(str("sni"))
	info.ALPN = splitList(str("alpn"))
	info.Fingerprint = strings.ToLower(str("fp"))
	info.PublicKey = str("pbk")
	info.ShortID = str("sid")
	info.Insecure = truthy(str("allowInsecure")) || truthy(str("skip-cert-verify"))
	return info, nil
}

func parseShadowsocks(raw string) (Info, error) {
	body := raw[strings.Index(raw, "://")+3:]
	remark := ""
	if i := strings.Index(body, "#"); i >= 0 {
		remark, _ = url.PathUnescape(body[i+1:])
		body = body[:i]
	}
	query := ""
	if i := strings.Index(body, "?"); i >= 0 {
		query = body[i+1:]
		body = body[:i]
	}
	body = strings.TrimSuffix(body, "/")
	var userinfo, hostport string
	if at := strings.LastIndex(body, "@"); at >= 0 {
		userinfo, hostport = body[:at], body[at+1:]
		if decoded, err := DecodeBase64(userinfo); err == nil && strings.Contains(string(decoded), ":") {
			userinfo = string(decoded)
		} else if unescaped, err := url.PathUnescape(userinfo); err == nil {
			userinfo = unescaped
		}
	} else {
		decoded, err := DecodeBase64(body)
		if err != nil {
			return Info{}, fmt.Errorf("ss base64: %w", err)
		}
		whole := string(decoded)
		at := strings.LastIndex(whole, "@")
		if at < 0 {
			return Info{}, fmt.Errorf("ss link missing server")
		}
		userinfo, hostport = whole[:at], whole[at+1:]
	}
	method, password, ok := strings.Cut(userinfo, ":")
	if !ok || method == "" || password == "" {
		return Info{}, fmt.Errorf("ss link missing method or password")
	}
	host, portText, err := net.SplitHostPort(hostport)
	if err != nil {
		return Info{}, fmt.Errorf("ss server: %w", err)
	}
	if strings.TrimSpace(host) == "" {
		return Info{}, fmt.Errorf("ss link missing host")
	}
	port, err := parsePort(portText, 0)
	if err != nil {
		return Info{}, err
	}
	info := Info{Protocol: domain.ProtocolShadowsocks, Server: strings.ToLower(host), Port: port, Method: strings.ToLower(method), Password: password, Network: "tcp", Security: "none", Remark: remark}
	if values, err := url.ParseQuery(query); err == nil {
		info.Plugin = values.Get("plugin")
	}
	return info, nil
}

// IdentityKey identifies the server behind a link while ignoring the remark
// and cosmetic parameters, so copies of one config posted under different
// names collapse into one entry.
func (i Info) IdentityKey() string {
	credential := i.UUID
	switch i.Protocol {
	case domain.ProtocolShadowsocks:
		credential = i.Method + ":" + i.Password
	case domain.ProtocolTrojan, domain.ProtocolHysteria2:
		credential = i.Password
	case domain.ProtocolTUIC:
		credential = i.UUID + ":" + i.Password
	}
	pathKey := i.Path
	if i.Network == "grpc" {
		pathKey = i.ServiceName
	}
	sni := i.SNI
	if sni == "" {
		sni = i.HostHeader
	}
	return strings.Join([]string{string(i.Protocol), strings.ToLower(i.Server), strconv.Itoa(i.Port), credential, i.Network, pathKey, strings.ToLower(sni), i.Security}, "|")
}

// ServerKey identifies one server account: the endpoint (host and port)
// plus the credential, whatever the protocol label, remark or cosmetic
// parameters. Copies that differ only in a randomised SNI subdomain, a
// fingerprint or a Reality key of the same inbound collapse into one key,
// which IdentityKey keeps apart. For CDN transports (ws, grpc,
// httpupgrade, xhttp, h2) the Host/SNI is part of the key, because one
// CDN edge address fronts many unrelated backends.
func (i Info) ServerKey() string {
	credential := i.UUID
	switch i.Protocol {
	case domain.ProtocolShadowsocks:
		credential = i.Method + ":" + i.Password
	case domain.ProtocolTrojan, domain.ProtocolHysteria2:
		credential = i.Password
	case domain.ProtocolTUIC:
		credential = i.UUID + ":" + i.Password
	}
	parts := []string{strings.ToLower(strings.Trim(i.Server, "[]")), strconv.Itoa(i.Port), credential}
	switch strings.ToLower(i.Network) {
	case "ws", "grpc", "httpupgrade", "xhttp", "splithttp", "h2", "http":
		host := i.HostHeader
		if host == "" {
			host = i.SNI
		}
		parts = append(parts, strings.ToLower(host))
	}
	return strings.Join(parts, "|")
}

// HostIsIP reports whether the server is a literal IP address.
func (i Info) HostIsIP() bool { return net.ParseIP(strings.Trim(i.Server, "[]")) != nil }

// ShortProtocol is the label used in remarks and split output file names.
func ShortProtocol(protocol domain.Protocol) string {
	if protocol == domain.ProtocolShadowsocks {
		return "ss"
	}
	return string(protocol)
}

// isoAlpha2 is the ISO 3166-1 alpha-2 code set; anything else (XX, ZZ,
// T1, ...) has no flag and must not invent one.
const isoAlpha2 = "AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW"

// NormalizeCountryCode upper-cases a country code, maps the common UK
// alias to GB, and returns "" for anything that is not a real ISO code.
func NormalizeCountryCode(countryCode string) string {
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	if cc == "UK" {
		cc = "GB"
	}
	if len(cc) != 2 || !strings.Contains(" "+isoAlpha2+" ", " "+cc+" ") {
		return ""
	}
	return cc
}

// Flag converts an ISO country code to its emoji flag.
func Flag(countryCode string) string {
	cc := NormalizeCountryCode(countryCode)
	if cc == "" {
		return "🌐"
	}
	return string([]rune{rune(cc[0]) - 'A' + 0x1F1E6, rune(cc[1]) - 'A' + 0x1F1E6})
}

// Remark builds the uniform remark "🇩🇪 DE | vless | 42ms".
func Remark(countryCode string, protocol domain.Protocol, latencyMillis int) string {
	cc := NormalizeCountryCode(countryCode)
	flag := Flag(cc)
	if cc == "" {
		cc, flag = "XX", "🌐"
	}
	parts := []string{flag + " " + cc, ShortProtocol(protocol)}
	if latencyMillis > 0 {
		parts = append(parts, strconv.Itoa(latencyMillis)+"ms")
	}
	return strings.Join(parts, " | ")
}

// Rename returns the link with its remark replaced.
func Rename(raw, remark string) (string, error) {
	raw = strings.TrimSpace(raw)
	scheme, _, ok := strings.Cut(raw, "://")
	if !ok {
		return "", fmt.Errorf("not a share link")
	}
	if strings.EqualFold(scheme, "vmess") {
		payload := raw[len(scheme)+3:]
		if i := strings.IndexAny(payload, "#?"); i >= 0 {
			payload = payload[:i]
		}
		decoded, err := DecodeBase64(payload)
		if err != nil {
			return "", err
		}
		var fields map[string]any
		if err := json.Unmarshal(decoded, &fields); err != nil {
			return "", err
		}
		fields["ps"] = remark
		encoded, err := marshalSorted(fields)
		if err != nil {
			return "", err
		}
		return "vmess://" + base64.StdEncoding.EncodeToString(encoded), nil
	}
	if i := strings.Index(raw, "#"); i >= 0 {
		raw = raw[:i]
	}
	return raw + "#" + (&url.URL{Fragment: remark}).EscapedFragment(), nil
}

// DecodeBase64 accepts standard, URL-safe, padded and unpadded base64.
func DecodeBase64(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimRight(value, "=")
	if unescaped, err := url.PathUnescape(value); err == nil {
		value = strings.TrimRight(unescaped, "=")
	}
	for _, enc := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if decoded, err := enc.DecodeString(value); err == nil {
			return decoded, nil
		}
	}
	return nil, fmt.Errorf("invalid base64")
}

func marshalSorted(fields map[string]any) ([]byte, error) {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteByte('{')
	for index, key := range keys {
		if index > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(key)
		v, err := json.Marshal(fields[key])
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return []byte(b.String()), nil
}

func parsePort(value string, def int) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		if def > 0 {
			return def, nil
		}
		return 0, fmt.Errorf("missing port")
	}
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid port %q", value)
	}
	return port, nil
}

func anyString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func splitList(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func truthy(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// UniqueLinks drops links whose identity (server + credential + transport,
// ignoring the remark) was already listed, keeping the first occurrence.
// Lines that are not parseable share links are compared verbatim.
func UniqueLinks(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		key := value
		if info, err := Parse(value); err == nil {
			key = info.IdentityKey()
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, value)
	}
	return out
}

// WithAddress returns the link pointed at a different server address (for
// example a clean CDN edge IP) while keeping it working through the same CDN
// host: the original domain becomes the Host header and the TLS SNI when the
// link did not set them. Only vless, vmess and trojan links are rewritten.
func WithAddress(raw, address string) (string, error) {
	raw = strings.TrimSpace(raw)
	if net.ParseIP(strings.Trim(address, "[]")) == nil {
		return "", fmt.Errorf("address must be an IP")
	}
	scheme, _, ok := strings.Cut(raw, "://")
	if !ok {
		return "", fmt.Errorf("not a share link")
	}
	switch strings.ToLower(scheme) {
	case "vmess":
		payload := raw[len(scheme)+3:]
		if i := strings.IndexAny(payload, "#?"); i >= 0 {
			payload = payload[:i]
		}
		decoded, err := DecodeBase64(payload)
		if err != nil {
			return "", err
		}
		var fields map[string]any
		if err := json.Unmarshal(decoded, &fields); err != nil {
			return "", err
		}
		original := strings.TrimSpace(anyString(fields["add"]))
		host := strings.TrimSpace(anyString(fields["host"]))
		if host == "" && net.ParseIP(original) == nil {
			host = original
			fields["host"] = host
		}
		if strings.EqualFold(anyString(fields["tls"]), "tls") && strings.TrimSpace(anyString(fields["sni"])) == "" && host != "" {
			fields["sni"] = strings.Split(host, ",")[0]
		}
		fields["add"] = strings.Trim(address, "[]")
		encoded, err := marshalSorted(fields)
		if err != nil {
			return "", err
		}
		return "vmess://" + base64.StdEncoding.EncodeToString(encoded), nil
	case "vless", "trojan":
		u, err := url.Parse(raw)
		if err != nil {
			return "", err
		}
		original := u.Hostname()
		port := u.Port()
		if port == "" {
			port = "443"
		}
		q := u.Query()
		host := q.Get("host")
		if host == "" && net.ParseIP(original) == nil {
			host = original
			q.Set("host", host)
		}
		security := strings.ToLower(q.Get("security"))
		if strings.EqualFold(scheme, "trojan") && security == "" {
			security = "tls"
		}
		if security == "tls" && q.Get("sni") == "" && q.Get("peer") == "" && host != "" {
			q.Set("sni", strings.Split(host, ",")[0])
		}
		u.Host = net.JoinHostPort(strings.Trim(address, "[]"), port)
		u.RawQuery = q.Encode()
		return u.String(), nil
	default:
		return "", fmt.Errorf("address rewrite is not supported for %s links", scheme)
	}
}
