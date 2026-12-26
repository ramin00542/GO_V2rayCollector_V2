package linkinfo

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

const uuid = "b831381d-6324-4d53-ad4f-8cda48b30811"

func vmessLink(t *testing.T, json string) string {
	t.Helper()
	return "vmess://" + base64.StdEncoding.EncodeToString([]byte(json))
}

func TestParseVLESSReality(t *testing.T) {
	info, err := Parse("vless://" + uuid + "@Example.COM:8443?security=reality&sni=www.microsoft.com&pbk=PUBKEY&sid=ab12&fp=chrome&type=tcp&flow=xtls-rprx-vision#My%20Server")
	if err != nil {
		t.Fatal(err)
	}
	if info.Protocol != domain.ProtocolVLESS || info.Server != "example.com" || info.Port != 8443 || info.UUID != uuid {
		t.Fatalf("unexpected basics: %#v", info)
	}
	if info.Security != "reality" || info.PublicKey != "PUBKEY" || info.ShortID != "ab12" || info.Flow != "xtls-rprx-vision" || info.Remark != "My Server" {
		t.Fatalf("unexpected reality fields: %#v", info)
	}
}

func TestParseVMessWS(t *testing.T) {
	link := vmessLink(t, `{"v":"2","ps":"name","add":"1.2.3.4","port":"443","id":"`+uuid+`","aid":"0","net":"ws","type":"none","host":"cdn.example.com","path":"/ws","tls":"tls","sni":"cdn.example.com"}`)
	info, err := Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Protocol != domain.ProtocolVMess || info.Network != "ws" || info.Path != "/ws" || info.HostHeader != "cdn.example.com" || info.Security != "tls" || info.VMessCipher != "auto" || info.Port != 443 {
		t.Fatalf("unexpected vmess: %#v", info)
	}
	if !info.HostIsIP() {
		t.Fatal("1.2.3.4 should be an IP literal")
	}
}

func TestParseShadowsocksForms(t *testing.T) {
	sip002 := "ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:secret")) + "@5.6.7.8:8388#tag"
	plain := "ss://2022-blake3-aes-128-gcm:abc%2Bdef%3D@5.6.7.8:443"
	legacy := "ss://" + base64.StdEncoding.EncodeToString([]byte("chacha20-ietf-poly1305:pw@9.9.9.9:1234")) + "#old"
	for _, tc := range []struct {
		link, method, password, server string
		port                           int
	}{
		{sip002, "aes-256-gcm", "secret", "5.6.7.8", 8388},
		{plain, "2022-blake3-aes-128-gcm", "abc+def=", "5.6.7.8", 443},
		{legacy, "chacha20-ietf-poly1305", "pw", "9.9.9.9", 1234},
	} {
		info, err := Parse(tc.link)
		if err != nil {
			t.Fatalf("%s: %v", tc.link, err)
		}
		if info.Method != tc.method || info.Password != tc.password || info.Server != tc.server || info.Port != tc.port {
			t.Fatalf("%s: got %#v", tc.link, info)
		}
	}
}

func TestParseOtherProtocols(t *testing.T) {
	trojan, err := Parse("trojan://pass@t.example.com:443?type=grpc&serviceName=svc&sni=t.example.com")
	if err != nil || trojan.Security != "tls" || trojan.Network != "grpc" || trojan.ServiceName != "svc" || trojan.Password != "pass" {
		t.Fatalf("trojan: %#v %v", trojan, err)
	}
	hy2, err := Parse("hy2://auth@h.example.com:8443?sni=h.example.com&obfs=salamander&obfs-password=x")
	if err != nil || hy2.Protocol != domain.ProtocolHysteria2 || hy2.Password != "auth" || hy2.Obfs != "salamander" {
		t.Fatalf("hy2: %#v %v", hy2, err)
	}
	tuic, err := Parse("tuic://" + uuid + ":pw@u.example.com:443?congestion_control=bbr")
	if err != nil || tuic.Protocol != domain.ProtocolTUIC || tuic.Password != "pw" || tuic.Congestion != "bbr" {
		t.Fatalf("tuic: %#v %v", tuic, err)
	}
	if _, err := Parse("socks://1.2.3.4:1080"); err == nil {
		t.Fatal("socks links are not handled by linkinfo")
	}
	if _, err := Parse("vless://@host:443"); err == nil {
		t.Fatal("missing credential must fail")
	}
}

func TestIdentityKeyIgnoresRemarkAndParameterOrder(t *testing.T) {
	a, _ := Parse("vless://" + uuid + "@example.com:443?type=ws&path=%2Fp&security=tls&sni=s.example.com#First")
	b, _ := Parse("vless://" + strings.ToUpper(uuid) + "@EXAMPLE.com:443?sni=s.example.com&security=tls&path=%2Fp&type=ws&fp=chrome#Second%20copy")
	if a.IdentityKey() != b.IdentityKey() {
		t.Fatalf("keys differ:\n%s\n%s", a.IdentityKey(), b.IdentityKey())
	}
	c, _ := Parse("vless://" + uuid + "@example.com:8443?type=ws&path=%2Fp&security=tls&sni=s.example.com")
	d, _ := Parse("vless://" + uuid + "@example.com:443?type=ws&path=%2Fother&security=tls&sni=s.example.com")
	if a.IdentityKey() == c.IdentityKey() || a.IdentityKey() == d.IdentityKey() {
		t.Fatal("different port or path must give a different identity")
	}
	s1, _ := Parse("ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:secret")) + "@5.6.7.8:8388#one")
	s2, _ := Parse("ss://aes-256-gcm:secret@5.6.7.8:8388#two")
	if s1.IdentityKey() != s2.IdentityKey() {
		t.Fatal("ss encodings of one server must collapse")
	}
}

func TestRenameAndRemark(t *testing.T) {
	remark := Remark("de", domain.ProtocolVLESS, 42)
	if remark != "🇩🇪 DE | vless | 42ms" {
		t.Fatalf("unexpected remark %q", remark)
	}
	if got := Remark("", domain.ProtocolShadowsocks, 0); got != "🌐 XX | ss" {
		t.Fatalf("unexpected unknown remark %q", got)
	}
	renamed, err := Rename("vless://"+uuid+"@example.com:443?security=tls#Old", remark)
	if err != nil {
		t.Fatal(err)
	}
	info, err := Parse(renamed)
	if err != nil || info.Remark != remark || info.Security != "tls" {
		t.Fatalf("renamed vless: %q %#v %v", renamed, info, err)
	}
	vmess := vmessLink(t, `{"ps":"old","add":"1.2.3.4","port":443,"id":"`+uuid+`","net":"tcp","tls":""}`)
	renamed, err = Rename(vmess, remark)
	if err != nil {
		t.Fatal(err)
	}
	info, err = Parse(renamed)
	if err != nil || info.Remark != remark || info.Port != 443 || info.Server != "1.2.3.4" {
		t.Fatalf("renamed vmess: %#v %v", info, err)
	}
}

func TestFlag(t *testing.T) {
	if Flag("US") != "🇺🇸" || Flag("x") != "🌐" || Flag("1A") != "🌐" {
		t.Fatal("unexpected flags")
	}
}
