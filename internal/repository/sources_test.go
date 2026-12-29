package repository

import "testing"

func TestNormalizeSourceURL(t *testing.T) {
	valid, ok := NormalizeSourceURL("https://example.org/list.txt#label")
	if !ok || valid != "https://example.org/list.txt" {
		t.Fatalf("unexpected normalized URL: %q, %v", valid, ok)
	}
	if _, ok := NormalizeSourceURL("http://example.org/list.txt"); ok {
		t.Fatal("HTTP source should not be accepted")
	}
}

func TestNormalizeSourceURLRejectsLocalTargets(t *testing.T) {
	rejected := []string{
		"https://localhost/list.txt",
		"https://LOCALHOST./list.txt",
		"https://sub.localhost/list.txt",
		"https://intranet/list.txt",
		"https://printer.local/list.txt",
		"https://metadata.google.internal/computeMetadata/v1/",
		"https://router.home.arpa/list.txt",
		"https://127.0.0.1/list.txt",
		"https://127.1/list.txt",
		"https://[::1]/list.txt",
		"https://10.0.0.5/list.txt",
		"https://172.16.4.2/list.txt",
		"https://192.168.1.10/list.txt",
		"https://169.254.169.254/latest/meta-data/",
		"https://100.64.0.1/list.txt",
		"https://[fe80::1]/list.txt",
		"https://[fc00::1]/list.txt",
		"https://0.0.0.0/list.txt",
	}
	for _, raw := range rejected {
		if got, ok := NormalizeSourceURL(raw); ok {
			t.Errorf("NormalizeSourceURL(%q) accepted as %q", raw, got)
		}
	}
}

func TestNormalizeSourceURLKeepsPublicTargets(t *testing.T) {
	accepted := map[string]string{
		"https://sub.example.org:8443/list.txt?token=abc#frag": "https://sub.example.org:8443/list.txt?token=abc",
		"https://example.org./list.txt":                        "https://example.org./list.txt",
		"https://1.1.1.1/list.txt":                             "https://1.1.1.1/list.txt",
		"https://[2606:4700:4700::1111]/list.txt":              "https://[2606:4700:4700::1111]/list.txt",
		"  https://Example.ORG/list.txt  ":                     "https://Example.ORG/list.txt",
	}
	for raw, want := range accepted {
		got, ok := NormalizeSourceURL(raw)
		if !ok || got != want {
			t.Errorf("NormalizeSourceURL(%q) = %q, %v; want %q, true", raw, got, ok, want)
		}
	}
}
