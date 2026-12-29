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

// IsSourceID reports whether s has the shape of a SourceID value: "src-"
// followed by 10 lowercase hex digits.
func IsSourceID(s string) bool {
	if len(s) != len("src-")+10 || !strings.HasPrefix(s, "src-") {
		return false
	}
	for _, r := range s[len("src-"):] {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
