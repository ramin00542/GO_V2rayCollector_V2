package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// SourceID is a short, stable label for a subscription source URL. State
// files record it instead of the URL, so they never hold subscription links
// while a config can still be traced back to the source in
// config/sources.json (hash each URL there and compare).
func SourceID(url string) string {
	url = strings.TrimSpace(url)
	if url == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(url))
	return "src-" + hex.EncodeToString(sum[:5])
}
