package parser

import (
	"html"
	"regexp"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

var codeBlock = regexp.MustCompile(`(?is)<(?:code|pre)\b[^>]*>(.*?)</(?:code|pre)>`)
var lineBreakTag = regexp.MustCompile(`(?i)<br\s*/?>`)
var anyTag = regexp.MustCompile(`(?s)<[^>]+>`)
var base64Blob = regexp.MustCompile(`[A-Za-z0-9+/_-]{60,}={0,2}`)
var whitespace = regexp.MustCompile(`\s+`)

// Limits that keep deep extraction cheap on large pages.
const (
	maxDeepBlobs     = 200
	maxDeepBlobBytes = 2 << 20
)

// ExtractDeep is Extract plus the places configs hide in public posts and
// subscription bodies: <code>/<pre> blocks (with their line breaks restored),
// base64 blobs that decode to share links, and whole bodies that are one
// (possibly line-wrapped) base64 subscription. Only valid configs are added
// from the extra places; their rejections are not counted, because most
// blobs are not configs at all.
func ExtractDeep(text string, keepUnknown bool) ([]domain.ParsedConfig, []Rejection) {
	configs, rejected, _ := ExtractDeepWithStats(text, keepUnknown)
	return configs, rejected
}

// ExtractDeepWithStats is ExtractDeep plus the count of web links the plain
// pass skipped (ErrNotConfig).
func ExtractDeepWithStats(text string, keepUnknown bool) ([]domain.ParsedConfig, []Rejection, Stats) {
	configs, rejected, stats := ExtractWithStats(text, keepUnknown)
	seen := make(map[string]bool, len(configs))
	for _, config := range configs {
		seen[config.Fingerprint] = true
	}
	add := func(found []domain.ParsedConfig) {
		for _, config := range found {
			if !seen[config.Fingerprint] {
				seen[config.Fingerprint] = true
				configs = append(configs, config)
			}
		}
	}
	tryBase64 := func(value string) {
		value = whitespace.ReplaceAllString(value, "")
		if len(value) < 16 || len(value) > maxDeepBlobBytes {
			return
		}
		decoded, ok := DecodeBase64Text(value)
		if !ok || !strings.Contains(decoded, "://") {
			return
		}
		found, _ := Extract(decoded, keepUnknown)
		add(found)
	}

	for _, match := range codeBlock.FindAllStringSubmatch(text, maxDeepBlobs) {
		inner := lineBreakTag.ReplaceAllString(match[1], "\n")
		inner = html.UnescapeString(anyTag.ReplaceAllString(inner, ""))
		found, _ := Extract(inner, keepUnknown)
		add(found)
		tryBase64(inner)
	}

	plain := lineBreakTag.ReplaceAllString(text, "\n")
	plain = html.UnescapeString(anyTag.ReplaceAllString(plain, " "))
	trimmed := strings.TrimSpace(plain)
	if len(configs) == 0 && trimmed != "" && !strings.Contains(trimmed, " ") {
		// A whole body that is one line-wrapped base64 subscription.
		tryBase64(trimmed)
	}
	for _, blob := range base64Blob.FindAllString(plain, maxDeepBlobs) {
		tryBase64(blob)
	}
	return configs, rejected, stats
}
