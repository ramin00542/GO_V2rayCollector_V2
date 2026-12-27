package domain

import "strconv"

// MTProxy is one Telegram MTProto proxy link found in a public source.
type MTProxy struct {
	Server string `json:"server"`
	Port   int    `json:"port"`
	Secret string `json:"secret"`
	Source string `json:"source,omitempty"`
}

// Key is the de-duplication identity of a proxy.
func (p MTProxy) Key() string {
	return p.Server + ":" + strconv.Itoa(p.Port) + ":" + p.Secret
}
