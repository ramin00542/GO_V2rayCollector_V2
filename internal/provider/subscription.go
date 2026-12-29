package provider

import (
	"context"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/mtproxy"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/parser"
)

type SubscriptionProvider struct {
	client      *fetch.Client
	limiter     *fetch.Limiter
	keepUnknown bool
}

func NewSubscriptionProvider(client *fetch.Client, limiter *fetch.Limiter, keepUnknown bool) *SubscriptionProvider {
	return &SubscriptionProvider{client: client, limiter: limiter, keepUnknown: keepUnknown}
}

// subscriptionProxySource labels MTProto proxies found in a subscription with
// the source's short ID, never its URL: the label is copied into the public
// proxy list, and a subscription URL can carry a personal token.
func subscriptionProxySource(rawURL string) string {
	return "source:" + domain.SourceID(rawURL)
}

func (p *SubscriptionProvider) Fetch(ctx context.Context, source domain.Source) domain.ProviderResult {
	result := domain.ProviderResult{SourceURL: source.URL, SourceKind: source.Kind}
	if p == nil || p.client == nil {
		result.Error = "subscription provider is not initialized"
		return result
	}
	if !source.Enabled {
		return result
	}
	response, err := p.client.Get(ctx, source.URL, p.limiter)
	if err != nil {
		recordError(&result, err)
		return result
	}
	result.HTTPStatus = response.StatusCode
	result.BytesRead = len(response.Body)
	body := string(response.Body)
	result.Discovered = DiscoverPublicLinks(body)
	result.MTProxies = mtproxy.Extract(body, subscriptionProxySource(source.URL))
	configs, rejected, stats := parser.ExtractWithStats(body, p.keepUnknown)
	// Base64 is a fallback only. A normal source is never replaced merely because
	// its raw text happens to also be valid base64.
	if len(configs) == 0 {
		if decoded, ok := parser.DecodeBase64Text(strings.TrimSpace(body)); ok {
			configs, rejected, stats = parser.ExtractWithStats(decoded, p.keepUnknown)
			result.Discovered = mergeLinks(result.Discovered, DiscoverPublicLinks(decoded))
			result.MTProxies = mtproxy.Dedupe(result.MTProxies, mtproxy.Extract(decoded, subscriptionProxySource(source.URL)))
		}
	}
	// Deep extraction (code blocks, embedded or line-wrapped base64) only
	// adds configs a plain parse missed.
	if deep, _ := parser.ExtractDeep(body, p.keepUnknown); len(deep) > len(configs) {
		seen := map[string]bool{}
		for _, config := range configs {
			seen[config.Fingerprint] = true
		}
		for _, config := range deep {
			if !seen[config.Fingerprint] {
				seen[config.Fingerprint] = true
				configs = append(configs, config)
			}
		}
	}
	result.Configs = configs
	result.Accepted = len(configs)
	result.Extracted = len(configs) + len(rejected)
	result.Rejected = len(rejected)
	result.SkippedWeb = stats.SkippedWeb
	return result
}

func mergeLinks(left, right []domain.DiscoveredLink) []domain.DiscoveredLink {
	seen := map[domain.DiscoveredLink]bool{}
	out := make([]domain.DiscoveredLink, 0, len(left)+len(right))
	for _, link := range append(append([]domain.DiscoveredLink{}, left...), right...) {
		if !seen[link] {
			seen[link] = true
			out = append(out, link)
		}
	}
	return out
}
