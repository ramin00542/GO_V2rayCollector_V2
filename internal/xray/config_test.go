package xray

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

func mustInfo(t *testing.T, link string) linkinfo.Info {
	t.Helper()
	info, err := linkinfo.Parse(link)
	if err != nil {
		t.Fatalf("parse %s: %v", link, err)
	}
	return info
}

func TestClientConfigVLESSReality(t *testing.T) {
	info := mustInfo(t, "vless://11111111-2222-3333-4444-555555555555@example.com:443?security=reality&sni=www.microsoft.com&pbk=KEY&sid=01&type=tcp&flow=xtls-rprx-vision")
	raw, err := ClientConfig(info, 10808)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Inbounds []struct {
			Listen   string `json:"listen"`
			Port     int    `json:"port"`
			Protocol string `json:"protocol"`
		} `json:"inbounds"`
		Outbounds []struct {
			Protocol string         `json:"protocol"`
			Settings map[string]any `json:"settings"`
			Stream   struct {
				Network  string         `json:"network"`
				Security string         `json:"security"`
				Reality  map[string]any `json:"realitySettings"`
			} `json:"streamSettings"`
		} `json:"outbounds"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	if len(config.Inbounds) != 1 || config.Inbounds[0].Listen != "127.0.0.1" || config.Inbounds[0].Port != 10808 || config.Inbounds[0].Protocol != "socks" {
		t.Fatalf("unexpected inbound: %+v", config.Inbounds)
	}
	out := config.Outbounds[0]
	if out.Protocol != "vless" || out.Settings["address"] != "example.com" || out.Settings["flow"] != "xtls-rprx-vision" {
		t.Fatalf("unexpected outbound: %+v", out)
	}
	if _, legacy := out.Settings["vnext"]; legacy {
		t.Fatal("xray v26 rejects settings.vnext; flat settings are required")
	}
	if out.Stream.Security != "reality" || out.Stream.Reality["publicKey"] != "KEY" || out.Stream.Reality["serverName"] != "www.microsoft.com" {
		t.Fatalf("unexpected reality: %+v", out.Stream)
	}
}

func TestOutboundTransports(t *testing.T) {
	vmess := "vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"add":"1.2.3.4","port":"443","id":"11111111-2222-3333-4444-555555555555","net":"ws","host":"h.example.com","path":"/ws","tls":"tls"}`))
	cases := map[string]string{
		vmess: "wsSettings",
		"trojan://pw@t.example.com:443?type=grpc&serviceName=svc":                                              "grpcSettings",
		"vless://11111111-2222-3333-4444-555555555555@x.example.com:443?security=tls&type=httpupgrade&path=/u": "httpupgradeSettings",
		"vless://11111111-2222-3333-4444-555555555555@x.example.com:443?security=tls&type=xhttp&path=/x":       "xhttpSettings",
	}
	for link, key := range cases {
		out, err := Outbound(mustInfo(t, link))
		if err != nil {
			t.Fatalf("%s: %v", link, err)
		}
		stream := out["streamSettings"].(map[string]any)
		if _, ok := stream[key]; !ok {
			t.Fatalf("%s: missing %s in %v", link, key, stream)
		}
		if stream["security"] != "tls" {
			t.Fatalf("%s: expected tls, got %v", link, stream["security"])
		}
	}
	ss, err := Outbound(mustInfo(t, "ss://aes-256-gcm:pw@5.6.7.8:8388"))
	if err != nil || ss["protocol"] != "shadowsocks" {
		t.Fatalf("ss: %v %v", ss, err)
	}
}

func TestOutboundUnsupported(t *testing.T) {
	for _, link := range []string{
		"hy2://pw@h.example.com:443",
		"ss://aes-256-cfb:pw@5.6.7.8:8388",
		"ss://aes-256-gcm:pw@5.6.7.8:8388?plugin=v2ray-plugin",
		"vless://11111111-2222-3333-4444-555555555555@x.example.com:80?type=ws",
		"vless://11111111-2222-3333-4444-555555555555@x.example.com:443?security=tls&type=quic",
	} {
		_, err := Outbound(mustInfo(t, link))
		var unsupported *UnsupportedError
		if !errors.As(err, &unsupported) {
			t.Fatalf("%s: expected UnsupportedError, got %v", link, err)
		}
	}
}
