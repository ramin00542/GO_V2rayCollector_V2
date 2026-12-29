package domain

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Web links and subscription-panel links are not configs. Panels hand out
// personal subscription URLs (host[:port]/sub/<token>); the token is a
// credential of a third party and must never be published, logged or kept
// as a "config". These helpers are the one shared definition of both rules,
// used by the parser, the publisher, purge-nonconfigs and the redaction of
// logs and reports.

// subscriptionToken matches an http(s) URL whose path has a /sub/ segment
// followed by a single token segment of 16+ URL-safe characters (optionally
// with dot-separated parts of 8+ characters, as signed tokens have), not
// followed by another path segment or a short file extension. The second
// group is the boundary character after the token, kept on redaction.
var subscriptionToken = regexp.MustCompile(`(?i)(https?://[^\s"'<>]*?/sub/[A-Za-z0-9_-]{16,}(?:\.[A-Za-z0-9_-]{8,})*)([^A-Za-z0-9_./-]|$)`)

// ownPublicPrefixes are this project's own public hosts; their /sub/ links
// are published subscription files, never third-party tokens.
var ownPublicPrefixes = []string{
	"ramin00542.github.io/",
	"raw.githubusercontent.com/ramin00542/v2ray-configs/",
	"cdn.jsdelivr.net/gh/ramin00542/v2ray-configs",
	"v2collector.ramin0057.workers.dev/",
}

// RedactedURL replaces a subscription URL that is not a source we know.
const RedactedURL = "<redacted>"

// IsOwnPublicURL reports whether raw points at one of the project's own
// public hosts (the public repository, its Pages site, jsDelivr mirror or
// the Cloudflare worker).
func IsOwnPublicURL(raw string) bool {
	lower := strings.ToLower(strings.TrimSpace(raw))
	for _, scheme := range []string{"https://", "http://"} {
		if !strings.HasPrefix(lower, scheme) {
			continue
		}
		rest := lower[len(scheme):]
		for _, prefix := range ownPublicPrefixes {
			if strings.HasPrefix(rest, prefix) || rest+"/" == prefix {
				return true
			}
		}
	}
	return false
}

// ContainsSubscriptionToken reports whether text contains an http(s)
// subscription-panel URL with a token (/sub/<token>) on a host that is not
// one of the project's own.
func ContainsSubscriptionToken(text string) bool {
	if !strings.Contains(strings.ToLower(text), "/sub/") {
		return false
	}
	for _, match := range subscriptionToken.FindAllStringSubmatch(text, -1) {
		if !IsOwnPublicURL(lastURL(match[1])) {
			return true
		}
	}
	return false
}

// RedactSubscriptionTokens replaces every third-party /sub/<token> URL in
// text with RedactedURL.
func RedactSubscriptionTokens(text string) string {
	if !strings.Contains(strings.ToLower(text), "/sub/") {
		return text
	}
	return subscriptionToken.ReplaceAllStringFunc(text, func(match string) string {
		groups := subscriptionToken.FindStringSubmatch(match)
		if len(groups) < 3 || IsOwnPublicURL(lastURL(groups[1])) {
			return match
		}
		return strings.TrimSuffix(groups[1], lastURL(groups[1])) + RedactedURL + groups[2]
	})
}

// lastURL returns the innermost http(s) URL of a match: the lazy pattern may
// start at an earlier URL embedded in the same token (own-link?url=...).
func lastURL(match string) string {
	lower := strings.ToLower(match)
	index := strings.LastIndex(lower, "http://")
	if i := strings.LastIndex(lower, "https://"); i > index {
		index = i
	}
	if index <= 0 {
		return match
	}
	return match[index:]
}

// RedactSourceURL removes a source URL from a message (typically an error
// from fetching it: fetch.HTTPError "GET <url>: HTTP 404", net/http
// `Get "<url>": ...`) by replacing it with SourceID(sourceURL), and removes
// any other third-party /sub/<token> URL. Use it before an error reaches a
// log, a report or a state file.
//
// The link is matched in the spellings it takes when it travels through
// error text: as written, normalised by net/url, with the password masked
// by URL.Redacted, with or without a trailing slash, with a lower-case
// host, percent-encoded, and with JSON-escaped slashes. Credential-like
// pieces of the link (16+ character path segments, query values and a
// userinfo password) are replaced on their own too, because one of them can
// reach a message escaped or quoted without the rest of the URL.
func RedactSourceURL(message, sourceURL string) string {
	sourceURL = strings.TrimSpace(sourceURL)
	if sourceURL != "" {
		id := SourceID(sourceURL)
		for _, variant := range sourceURLVariants(sourceURL) {
			message = strings.ReplaceAll(message, variant, id)
		}
		for _, secret := range sourceURLSecrets(sourceURL) {
			message = strings.ReplaceAll(message, secret, id)
		}
	}
	return RedactSubscriptionTokens(message)
}

// sourceURLVariants lists the spellings of a source link in error text,
// longest first so a longer spelling is never half-replaced by a shorter
// one.
func sourceURLVariants(sourceURL string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(v string) {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	add(sourceURL)
	add(strings.ReplaceAll(sourceURL, "/", `\/`))
	add(url.QueryEscape(sourceURL))
	add(url.PathEscape(sourceURL))
	if parsed, err := url.Parse(sourceURL); err == nil {
		add(parsed.String())
		add(parsed.Redacted())
		if parsed.Host != "" {
			lower := *parsed
			lower.Host = strings.ToLower(parsed.Host)
			add(lower.String())
		}
		if path := parsed.Path; path != "" && path != "/" {
			trimmed := strings.TrimSuffix(path, "/")
			withoutSlash := *parsed
			withoutSlash.Path = trimmed
			withSlash := *parsed
			withSlash.Path = trimmed + "/"
			add(withoutSlash.String())
			add(withSlash.String())
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

// minRedactedSecretLen is the shortest credential-like piece redacted on
// its own (without the surrounding URL). Subscription tokens, panel keys
// and UUIDs are longer; ordinary words in a URL path are not matched.
const minRedactedSecretLen = 16

// sourceURLSecrets returns the credential-like pieces of a source link:
// the userinfo password, and every path segment (raw and percent-decoded)
// and query value of minRedactedSecretLen or more characters, each also in
// its percent-encoded spellings.
func sourceURLSecrets(sourceURL string) []string {
	parsed, err := url.Parse(sourceURL)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		if len(raw) < minRedactedSecretLen {
			return
		}
		for _, v := range []string{raw, url.QueryEscape(raw), url.PathEscape(raw)} {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	if parsed.User != nil {
		if password, ok := parsed.User.Password(); ok {
			add(password)
		}
	}
	for _, segment := range strings.Split(parsed.EscapedPath(), "/") {
		add(segment)
	}
	for _, segment := range strings.Split(parsed.Path, "/") {
		add(segment)
	}
	for _, values := range parsed.Query() {
		for _, value := range values {
			add(value)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

// proxyQueryKeys are the query keys an http(s) proxy link may carry: remark
// keys that only name the link, and sni (the TLS server name of an https
// proxy, as the published https proxies with credentials use it).
var proxyQueryKeys = map[string]bool{"remarks": true, "remark": true, "ps": true, "name": true, "sni": true}

// IsHTTPProxyURL reports whether an http:// or https:// link is a proxy
// config: user and password (user:pass@), a host, a valid port, an empty
// path or "/", and no query except remark keys and sni. A fragment (display name)
// is allowed. Web pages, subscription links and bare host:port URLs are not
// proxy configs.
func IsHTTPProxyURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Opaque != "" {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	if parsed.User == nil || parsed.User.Username() == "" {
		return false
	}
	if password, ok := parsed.User.Password(); !ok || password == "" {
		return false
	}
	if parsed.Hostname() == "" || !validPort(parsed.Port()) {
		return false
	}
	if parsed.Path != "" && parsed.Path != "/" {
		return false
	}
	if parsed.RawQuery != "" {
		query, err := url.ParseQuery(parsed.RawQuery)
		if err != nil {
			return false
		}
		for key := range query {
			if !proxyQueryKeys[strings.ToLower(key)] {
				return false
			}
		}
	}
	return true
}

func validPort(raw string) bool {
	if raw == "" || len(raw) > 5 {
		return false
	}
	port := 0
	for _, r := range raw {
		if r < '0' || r > '9' {
			return false
		}
		port = port*10 + int(r-'0')
	}
	return port >= 1 && port <= 65535
}

// isTelegramProxyLink matches the t.me proxy links the parser treats as
// MTProto / Telegram SOCKS configs.
func isTelegramProxyLink(lower string) bool {
	return strings.HasPrefix(lower, "https://t.me/proxy?") || strings.HasPrefix(lower, "https://t.me/socks?")
}

// IsWebURL reports whether value is an http(s) link that is not a config:
// not a credential proxy (IsHTTPProxyURL) and not a t.me proxy link.
func IsWebURL(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	if isTelegramProxyLink(lower) {
		return false
	}
	return !IsHTTPProxyURL(value)
}

// IsNonConfigValue reports whether a stored or published value must be
// dropped: an http(s) web link (IsWebURL) that is not one of the project's
// own public links, or any value carrying a third-party subscription token.
func IsNonConfigValue(value string) bool {
	if IsWebURL(value) && !IsOwnPublicURL(value) {
		return true
	}
	return ContainsSubscriptionToken(value)
}
