package provider

import (
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/repository"
)

var telegramLink = regexp.MustCompile(`(?i)https?://(?:t\.me|telegram\.me)/(?:s/)?([a-zA-Z0-9_]+)(?:/[^\s<>'"]*)?`)

// Telegram paths that are not channels.
var telegramReserved = map[string]bool{"joinchat": true, "addstickers": true, "proxy": true, "socks": true, "share": true, "iv": true, "addlist": true, "addemoji": true, "boost": true, "c": true}
var httpsLink = regexp.MustCompile(`https://[^\s<>'"]+`)

// Telegram post bodies on the t.me/s preview; @mentions are only read
// inside them so page chrome (CSS at-rules, scripts) never matches.
var messageText = regexp.MustCompile(`(?s)<div class="tgme_widget_message_text[^"]*"[^>]*>(.*?)</div>`)
var mention = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.@/])@([A-Za-z][A-Za-z0-9_]{4,31})\b`)

// DiscoverPublicLinks extracts public references only; validation happens before promotion.
func DiscoverPublicLinks(text string) []domain.DiscoveredLink {
	seen := map[string]bool{}
	out := []domain.DiscoveredLink{}
	for _, match := range telegramLink.FindAllStringSubmatch(text, -1) {
		// t.me/name/123 (a post, or a forwarded-from header) still names
		// the channel.
		name := repository.NormalizeTelegramChannel(match[1])
		if name != "" && len(name) >= 5 && !telegramReserved[name] && !isBotName(name) && !seen["c:"+name] {
			seen["c:"+name] = true
			out = append(out, domain.DiscoveredLink{Kind: domain.DiscoveryChannel, Value: name})
		}
	}
	for _, raw := range httpsLink.FindAllString(text, -1) {
		raw = strings.TrimRight(raw, ".,;:)]}>\"")
		if strings.Contains(strings.ToLower(raw), "t.me/") {
			continue
		}
		normalized, ok := SubscriptionCandidate(raw)
		if ok && !seen["s:"+normalized] {
			seen["s:"+normalized] = true
			out = append(out, domain.DiscoveredLink{Kind: domain.DiscoverySource, Value: normalized})
		}
	}
	return out
}

// DiscoverMentions returns channel candidates from plain @mentions inside
// Telegram post bodies (forwarded-from headers and t.me links are covered
// by DiscoverPublicLinks).
func DiscoverMentions(page string) []domain.DiscoveredLink {
	seen := map[string]bool{}
	out := []domain.DiscoveredLink{}
	for _, block := range messageText.FindAllStringSubmatch(page, -1) {
		for _, match := range mention.FindAllStringSubmatch(block[1], -1) {
			name := repository.NormalizeTelegramChannel(match[1])
			if name == "" || isBotName(name) || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, domain.DiscoveredLink{Kind: domain.DiscoveryChannel, Value: name})
		}
	}
	return out
}

func isBotName(name string) bool { return strings.HasSuffix(strings.ToLower(name), "bot") }

// Hosts that serve raw files (any path is a plausible subscription).
var rawHosts = map[string]bool{
	"raw.githubusercontent.com":  true,
	"gist.githubusercontent.com": true,
	"cdn.jsdelivr.net":           true,
	"fastly.jsdelivr.net":        true,
	"gcore.jsdelivr.net":         true,
	"testingcf.jsdelivr.net":     true,
}

// Hosts that never serve subscriptions.
var deniedHosts = []string{
	"t.me", "telegram.me", "telegram.org", "telegra.ph", "youtube.com", "youtu.be", "instagram.com",
	"twitter.com", "x.com", "facebook.com", "fb.com", "google.com", "apple.com", "microsoft.com",
	"wikipedia.org", "linkedin.com", "tiktok.com", "reddit.com", "whatsapp.com", "discord.gg", "discord.com",
	"play.google.com", "apps.apple.com", "aparat.com", "medium.com", "virustotal.com",
}

var deniedExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true, ".ico": true,
	".mp4": true, ".mp3": true, ".apk": true, ".ipa": true, ".exe": true, ".msi": true, ".dmg": true,
	".zip": true, ".rar": true, ".7z": true, ".gz": true, ".pdf": true, ".css": true, ".js": true, ".html": true, ".htm": true, ".php": true,
}

var subscriptionWords = regexp.MustCompile(`(?i)(?:^|[/_.\-])(sub|subs|subscribe|subscription|subscriptions|configs?|v2ray|v2|xray|vless|vmess|trojan|ss|shadowsocks|ssr|hy2|hysteria2?|tuic|reality|proxy|proxies|mix|mixed|base64|b64|clash|singbox|sing-box|nodes?|servers?|freenode|collector)(?:$|[/_.\-0-9])`)

// rawPaste matches paste services' raw endpoints.
func rawPaste(host, p string) bool {
	switch {
	case host == "pastebin.com" && strings.HasPrefix(p, "/raw/"):
	case host == "paste.ee" && strings.HasPrefix(p, "/r/"):
	case (host == "rentry.co" || host == "rentry.org") && strings.HasSuffix(p, "/raw"):
	case (host == "gitlab.com" || host == "codeberg.org" || host == "bitbucket.org") && strings.Contains(p, "/raw/"):
	case host == "dpaste.org" && strings.HasSuffix(p, "/raw"):
	case host == "hastebin.com" && strings.HasPrefix(p, "/raw/"):
	default:
		return false
	}
	return true
}

// SubscriptionCandidate normalizes an HTTPS link into a subscription
// candidate: GitHub blob/raw pages become raw.githubusercontent.com URLs,
// gists and pastes become their raw form. It returns false for links that
// cannot be subscriptions (social sites, images, binaries, plain pages).
func SubscriptionCandidate(raw string) (string, bool) {
	normalized, ok := repository.NormalizeSourceURL(raw)
	if !ok {
		return "", false
	}
	parsed, err := url.Parse(normalized)
	if err != nil {
		return "", false
	}
	host := strings.ToLower(parsed.Hostname())
	parsed.Host = strings.ToLower(parsed.Host)
	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")

	switch host {
	case "github.com":
		// github.com/owner/repo/blob|raw/branch/path -> raw file.
		if len(segments) >= 5 && (segments[2] == "blob" || segments[2] == "raw") {
			return "https://raw.githubusercontent.com/" + segments[0] + "/" + segments[1] + "/" + strings.Join(segments[3:], "/"), true
		}
		return "", false
	case "gist.github.com":
		if len(segments) == 2 && segments[1] != "" {
			return "https://gist.githubusercontent.com/" + segments[0] + "/" + segments[1] + "/raw", true
		}
		return "", false
	case "pastebin.com":
		if len(segments) == 1 && len(segments[0]) >= 6 && segments[0] != "raw" {
			return "https://pastebin.com/raw/" + segments[0], true
		}
	}
	for _, denied := range deniedHosts {
		if host == denied || strings.HasSuffix(host, "."+denied) {
			return "", false
		}
	}
	if deniedExtensions[strings.ToLower(path.Ext(parsed.Path))] {
		return "", false
	}
	if rawHosts[host] || rawPaste(host, parsed.Path) {
		return parsed.String(), true
	}
	if parsed.Path == "" || parsed.Path == "/" {
		return "", false
	}
	if subscriptionWords.MatchString(parsed.Path) {
		return parsed.String(), true
	}
	switch strings.ToLower(path.Ext(parsed.Path)) {
	case ".txt", ".yaml", ".yml", ".conf":
		return parsed.String(), true
	}
	return "", false
}
