// Package xray turns share links into Xray-core client configurations and
// runs real connectivity probes through a short-lived xray process.
package xray

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// UnsupportedError marks links that Xray cannot run (for example QUIC based
// protocols or legacy stream ciphers). Callers may fall back to another tester.
type UnsupportedError struct{ Reason string }

func (e *UnsupportedError) Error() string { return "unsupported by xray: " + e.Reason }

var ssMethods = map[string]bool{
	"aes-128-gcm": true, "aes-256-gcm": true, "chacha20-poly1305": true, "chacha20-ietf-poly1305": true,
	"xchacha20-poly1305": true, "xchacha20-ietf-poly1305": true, "none": true, "plain": true,
	"2022-blake3-aes-128-gcm": true, "2022-blake3-aes-256-gcm": true, "2022-blake3-chacha20-poly1305": true,
}

// Outbound builds the Xray outbound object for a link.
func Outbound(info linkinfo.Info) (map[string]any, error) {
	out := map[string]any{"tag": "proxy"}
	switch info.Protocol {
	case domain.ProtocolVLESS:
		// Xray-core v26 uses the flat outbound "settings" layout; the old
		// "vnext"/"servers" arrays are rejected.
		settings := map[string]any{"address": info.Server, "port": info.Port, "id": info.UUID, "encryption": "none"}
		if info.Flow != "" {
			settings["flow"] = info.Flow
		}
		if info.Security == "" || info.Security == "none" {
			// Xray-core refuses plaintext VLESS towards public addresses.
			return nil, &UnsupportedError{Reason: "plaintext vless"}
		}
		out["protocol"] = "vless"
		out["settings"] = settings
	case domain.ProtocolVMess:
		out["protocol"] = "vmess"
		out["settings"] = map[string]any{"address": info.Server, "port": info.Port, "id": info.UUID, "security": info.VMessCipher}
	case domain.ProtocolTrojan:
		out["protocol"] = "trojan"
		out["settings"] = map[string]any{"address": info.Server, "port": info.Port, "password": info.Password}
	case domain.ProtocolShadowsocks:
		if info.Plugin != "" {
			return nil, &UnsupportedError{Reason: "shadowsocks plugin " + info.Plugin}
		}
		if !ssMethods[info.Method] {
			return nil, &UnsupportedError{Reason: "shadowsocks method " + info.Method}
		}
		out["protocol"] = "shadowsocks"
		out["settings"] = map[string]any{"address": info.Server, "port": info.Port, "method": info.Method, "password": info.Password}
	default:
		return nil, &UnsupportedError{Reason: "protocol " + string(info.Protocol)}
	}
	stream, err := streamSettings(info)
	if err != nil {
		return nil, err
	}
	out["streamSettings"] = stream
	return out, nil
}

func streamSettings(info linkinfo.Info) (map[string]any, error) {
	stream := map[string]any{}
	network := info.Network
	switch network {
	case "", "tcp", "raw":
		stream["network"] = "tcp"
		if info.HeaderType == "http" {
			request := map[string]any{"path": []string{orDefault(info.Path, "/")}}
			if info.HostHeader != "" {
				request["headers"] = map[string]any{"Host": strings.Split(info.HostHeader, ",")}
			}
			stream["tcpSettings"] = map[string]any{"header": map[string]any{"type": "http", "request": request}}
		}
	case "ws", "websocket":
		stream["network"] = "ws"
		ws := map[string]any{"path": orDefault(info.Path, "/")}
		if info.HostHeader != "" {
			ws["host"] = info.HostHeader
		}
		stream["wsSettings"] = ws
	case "grpc", "gun":
		stream["network"] = "grpc"
		stream["grpcSettings"] = map[string]any{"serviceName": info.ServiceName, "multiMode": info.Mode == "multi"}
	case "httpupgrade":
		stream["network"] = "httpupgrade"
		hu := map[string]any{"path": orDefault(info.Path, "/")}
		if info.HostHeader != "" {
			hu["host"] = info.HostHeader
		}
		stream["httpupgradeSettings"] = hu
	case "xhttp", "splithttp":
		stream["network"] = "xhttp"
		xh := map[string]any{"path": orDefault(info.Path, "/")}
		if info.HostHeader != "" {
			xh["host"] = info.HostHeader
		}
		if info.Mode != "" {
			xh["mode"] = info.Mode
		}
		stream["xhttpSettings"] = xh
	default:
		return nil, &UnsupportedError{Reason: "transport " + network}
	}
	switch info.Security {
	case "", "none":
		stream["security"] = "none"
	case "tls", "xtls":
		if info.Insecure {
			return nil, &UnsupportedError{Reason: "insecure TLS"}
		}
		tls := map[string]any{"serverName": firstNonEmpty(info.SNI, info.HostHeader, info.Server)}
		if len(info.ALPN) > 0 {
			tls["alpn"] = info.ALPN
		}
		if info.Fingerprint != "" {
			tls["fingerprint"] = info.Fingerprint
		}
		stream["security"] = "tls"
		stream["tlsSettings"] = tls
	case "reality":
		if info.PublicKey == "" {
			return nil, fmt.Errorf("reality link without public key")
		}
		reality := map[string]any{
			"serverName":  firstNonEmpty(info.SNI, info.Server),
			"fingerprint": orDefault(info.Fingerprint, "chrome"),
			"publicKey":   info.PublicKey,
			"shortId":     info.ShortID,
		}
		if info.SpiderX != "" {
			reality["spiderX"] = info.SpiderX
		}
		stream["security"] = "reality"
		stream["realitySettings"] = reality
	default:
		return nil, &UnsupportedError{Reason: "security " + info.Security}
	}
	return stream, nil
}

// ClientConfig builds a full Xray JSON config: a local SOCKS inbound on the
// given port routed to the link's outbound.
func ClientConfig(info linkinfo.Info, socksPort int) ([]byte, error) {
	outbound, err := Outbound(info)
	if err != nil {
		return nil, err
	}
	config := map[string]any{
		"log": map[string]any{"loglevel": "none"},
		"inbounds": []any{map[string]any{
			"tag": "socks-in", "listen": "127.0.0.1", "port": socksPort, "protocol": "socks",
			"settings": map[string]any{"auth": "noauth", "udp": false},
		}},
		"outbounds": []any{outbound},
	}
	return json.MarshalIndent(config, "", "  ")
}

func orDefault(value, def string) string {
	if strings.TrimSpace(value) == "" {
		return def
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
