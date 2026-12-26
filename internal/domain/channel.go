package domain

import "strings"

// maxChannelNameLength bounds channel names well above Telegram's own limit
// (32) so a hostile value can never become a very long path segment.
const maxChannelNameLength = 64

var channelPrefixes = []string{
	"https://t.me/s/", "http://t.me/s/", "https://t.me/", "http://t.me/",
	"https://telegram.me/s/", "http://telegram.me/s/", "https://telegram.me/", "http://telegram.me/",
	"t.me/s/", "t.me/", "telegram.me/s/", "telegram.me/",
}

// NormalizeChannelName turns any spelling of a public Telegram channel
// ("@Name", "t.me/name", "https://t.me/s/Name/") into its plain lower-case
// username. It returns "" when the value is not a plain channel name, so the
// result is always safe to use as a single file-system path segment.
func NormalizeChannelName(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.TrimPrefix(value, "@")
	for _, prefix := range channelPrefixes {
		if strings.HasPrefix(value, prefix) {
			value = value[len(prefix):]
			break
		}
	}
	value = strings.TrimRight(value, "/ .,;:!?#")
	if value == "" || len(value) > maxChannelNameLength {
		return ""
	}
	for _, r := range value {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return ""
		}
	}
	return value
}
