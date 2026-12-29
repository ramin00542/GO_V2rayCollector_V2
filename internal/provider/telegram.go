package provider

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/mtproxy"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/parser"
)

type TelegramProvider struct {
	client        *fetch.Client
	limiter       *fetch.Limiter
	publicBaseURL string
	keepUnknown   bool
	extraPages    int
	maxPageAge    time.Duration
	mentions      bool
	now           func() time.Time
}

// SetMentions turns plain @mentions in posts into channel candidates.
func (p *TelegramProvider) SetMentions(enabled bool) { p.mentions = enabled }

// SetHistory enables reading up to pages older pages of the public preview
// (?before=<oldest post id>), stopping once the oldest post on a page is
// older than maxAge. pages is capped at 3 to stay polite.
func (p *TelegramProvider) SetHistory(pages int, maxAge time.Duration) {
	if pages < 0 {
		pages = 0
	}
	if pages > 3 {
		pages = 3
	}
	p.extraPages = pages
	p.maxPageAge = maxAge
}

var telegramPostID = regexp.MustCompile(`data-post="[^"/]+/(\d+)"`)
var telegramPostTime = regexp.MustCompile(`<time datetime="([^"]+)"`)

// oldestPost returns the smallest post id on a preview page and the time of
// the oldest post (zero when no timestamp parses).
func oldestPost(body string) (int, time.Time) {
	oldestID := 0
	for _, match := range telegramPostID.FindAllStringSubmatch(body, -1) {
		if id, err := strconv.Atoi(match[1]); err == nil && (oldestID == 0 || id < oldestID) {
			oldestID = id
		}
	}
	var oldest time.Time
	for _, match := range telegramPostTime.FindAllStringSubmatch(body, -1) {
		if at, err := time.Parse(time.RFC3339, match[1]); err == nil && (oldest.IsZero() || at.Before(oldest)) {
			oldest = at
		}
	}
	return oldestID, oldest
}

func NewTelegramProvider(client *fetch.Client, limiter *fetch.Limiter, keepUnknown bool) *TelegramProvider {
	return &TelegramProvider{client: client, limiter: limiter, publicBaseURL: "https://t.me/s", keepUnknown: keepUnknown}
}

// SetPublicBaseURL is intended for controlled tests or an explicitly configured public mirror.
func (p *TelegramProvider) SetPublicBaseURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("telegram base URL must be HTTPS")
	}
	p.publicBaseURL = strings.TrimRight(rawURL, "/")
	return nil
}

func (p *TelegramProvider) Fetch(ctx context.Context, channel domain.Channel) domain.ProviderResult {
	result := domain.ProviderResult{SourceURL: channel.URL, SourceKind: domain.SourceTelegram}
	if p == nil || p.client == nil {
		result.Error = "Telegram provider is not initialized"
		return result
	}
	if !channel.Enabled {
		return result
	}
	name := strings.TrimSpace(channel.Name)
	if name == "" {
		result.Error = "channel name is empty"
		return result
	}
	response, err := p.client.Get(ctx, p.publicBaseURL+"/"+url.PathEscape(name), p.limiter)
	if err != nil {
		recordError(&result, err)
		return result
	}
	result.HTTPStatus = response.StatusCode
	result.BytesRead = len(response.Body)
	pages := []string{string(response.Body)}
	pages = append(pages, p.olderPages(ctx, name, string(response.Body))...)
	seen := map[string]bool{}
	discovered := map[domain.DiscoveredLink]bool{}
	for index, body := range pages {
		if index > 0 {
			result.BytesRead += len(body)
		}
		links := DiscoverPublicLinks(body)
		if p.mentions {
			links = append(links, DiscoverMentions(body)...)
		}
		for _, link := range links {
			if !discovered[link] {
				discovered[link] = true
				result.Discovered = append(result.Discovered, link)
			}
		}
		result.MTProxies = mtproxy.Dedupe(result.MTProxies, mtproxy.Extract(body, "telegram:"+name))
		configs, rejected, stats := parser.ExtractDeepWithStats(body, p.keepUnknown)
		for _, config := range configs {
			if !seen[config.Fingerprint] {
				seen[config.Fingerprint] = true
				result.Configs = append(result.Configs, config)
			}
		}
		result.Rejected += len(rejected)
		result.SkippedWeb += stats.SkippedWeb
	}
	result.Accepted = len(result.Configs)
	result.Extracted = result.Accepted + result.Rejected
	return result
}

// olderPages follows ?before= while the pages stay within maxPageAge. Any
// error simply ends paging: the first page is already collected.
func (p *TelegramProvider) olderPages(ctx context.Context, name, first string) []string {
	if p.extraPages == 0 {
		return nil
	}
	now := time.Now
	if p.now != nil {
		now = p.now
	}
	var pages []string
	body := first
	for len(pages) < p.extraPages {
		oldestID, oldestAt := oldestPost(body)
		if oldestID <= 1 || oldestAt.IsZero() || now().Sub(oldestAt) > p.maxPageAge {
			break
		}
		response, err := p.client.Get(ctx, p.publicBaseURL+"/"+url.PathEscape(name)+"?before="+strconv.Itoa(oldestID), p.limiter)
		if err != nil {
			break
		}
		body = string(response.Body)
		pages = append(pages, body)
	}
	return pages
}
