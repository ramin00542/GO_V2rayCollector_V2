package clientfmt

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

func proxies(t *testing.T) []Proxy {
	t.Helper()
	links := []string{
		"vless://11111111-2222-3333-4444-555555555555@r.example.com:443?security=reality&sni=www.microsoft.com&pbk=KEY&sid=01&fp=chrome&flow=xtls-rprx-vision",
		"trojan://pw@t.example.com:443?type=ws&path=%2Fws&host=t.example.com",
		"ss://chacha20-poly1305:pw@5.6.7.8:8388",
		"vless://11111111-2222-3333-4444-555555555555@x.example.com:443?security=tls&type=xhttp", // not expressible
		"ss://aes-256-gcm:pw@5.6.7.9:8388",
	}
	out := []Proxy{}
	for _, link := range links {
		info, err := linkinfo.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, Proxy{Name: "🇩🇪 DE | test \"quoted\"", Info: info})
	}
	return out
}

func TestClashIsValidYAMLWithGroups(t *testing.T) {
	raw, count := Clash(proxies(t))
	if count != 4 {
		t.Fatalf("expected 4 proxies (xhttp dropped), got %d", count)
	}
	var doc struct {
		Proxies []map[string]any `yaml:"proxies"`
		Groups  []struct {
			Name    string   `yaml:"name"`
			Type    string   `yaml:"type"`
			Proxies []string `yaml:"proxies"`
		} `yaml:"proxy-groups"`
		Rules []string `yaml:"rules"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid YAML: %v\n%s", err, raw)
	}
	if len(doc.Proxies) != 4 || len(doc.Groups) != 4 || doc.Groups[0].Type != "select" || doc.Groups[1].Type != "url-test" || doc.Groups[2].Type != "fallback" || doc.Groups[3].Type != "load-balance" {
		t.Fatalf("unexpected document: %+v", doc)
	}
	names := map[string]bool{}
	for _, proxy := range doc.Proxies {
		name := proxy["name"].(string)
		if names[name] {
			t.Fatalf("duplicate proxy name %q", name)
		}
		names[name] = true
	}
	if doc.Proxies[0]["reality-opts"] == nil || doc.Proxies[2]["cipher"] != "chacha20-ietf-poly1305" {
		t.Fatalf("unexpected proxy mappings: %+v", doc.Proxies)
	}
	if len(doc.Groups[0].Proxies) != 3+4 || doc.Rules[len(doc.Rules)-1] != "MATCH,"+selectGroup {
		t.Fatalf("unexpected groups or rules: %+v %+v", doc.Groups, doc.Rules)
	}
	for _, group := range doc.Groups[1:] {
		if len(group.Proxies) != 4 {
			t.Errorf("group %s has %d proxies, want every proxy", group.Name, len(group.Proxies))
		}
	}
	// Iranian sites and private ranges stay direct, without any GeoIP or
	// rule-set download (a missing database breaks the whole profile).
	rules := strings.Join(doc.Rules, "\n")
	for _, want := range []string{"DOMAIN-SUFFIX,ir,DIRECT", "IP-CIDR,192.168.0.0/16,DIRECT,no-resolve"} {
		if !strings.Contains(rules, want) {
			t.Errorf("rules lack %s", want)
		}
	}
	for _, banned := range []string{"GEOIP", "GEOSITE", "RULE-SET"} {
		if strings.Contains(rules, banned) {
			t.Errorf("rules need a database download: %s", banned)
		}
	}
}

func TestSingBoxProfile(t *testing.T) {
	raw, count, err := SingBox(proxies(t))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Outbounds []map[string]any `json:"outbounds"`
		Route     map[string]any   `json:"route"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if count != 4 || len(doc.Outbounds) != 4+3 || doc.Outbounds[0]["type"] != "selector" || doc.Outbounds[1]["type"] != "urltest" || doc.Route["final"] != "select" {
		t.Fatalf("unexpected profile: %s", raw)
	}
	rules, _ := doc.Route["rules"].([]any)
	if len(rules) != 3 || rules[0].(map[string]any)["action"] != "sniff" || rules[1].(map[string]any)["ip_is_private"] != true {
		t.Fatalf("unexpected route rules: %v", doc.Route)
	}
	if suffixes := rules[2].(map[string]any)["domain_suffix"].([]any); len(suffixes) != 1 || suffixes[0] != "ir" || rules[2].(map[string]any)["outbound"] != "direct" {
		t.Fatalf("unexpected .ir rule: %v", rules[2])
	}
	reality := doc.Outbounds[2]["tls"].(map[string]any)["reality"].(map[string]any)
	if reality["public_key"] != "KEY" {
		t.Fatalf("unexpected reality block: %v", reality)
	}
}

func TestEmptyProfilesStayValid(t *testing.T) {
	raw, count := Clash(nil)
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil || count != 0 {
		t.Fatalf("empty clash profile invalid: %v", err)
	}
	if _, _, err := SingBox(nil); err != nil {
		t.Fatal(err)
	}
}
