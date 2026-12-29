package quality

import (
	"context"
	"testing"
	"time"
)

// The sample from the user: 13.216.149.9 is AWS EC2 (ip-api: hosting,
// Amazon AS14618, US). It must classify as datacenter, never residential
// clean, even if a mobile flag or an advisory listing shows up.
func TestSampleDatacenterIPNeverResidential(t *testing.T) {
	info := &IPInfo{
		GeoOK: true, Country: "US", ISP: "Amazon.com, Inc.",
		Org: "AWS EC2 (us-east-1)", AS: "AS14618 Amazon.com, Inc.",
		Hosting: true, ASNCountry: "US",
	}
	if got := Classify(info); got != ClassDatacenter {
		t.Fatalf("13.216.149.9 class = %s, want datacenter", got)
	}
	info.Mobile = true
	if got := Classify(info); got != ClassDatacenter {
		t.Fatalf("mobile flag must not make a datacenter residential, got %s", got)
	}
	info.Listed = []string{"spam.spamrats.com"}
	if got := Classify(info); got != ClassFlagged {
		t.Fatalf("abuse listing must flag, got %s", got)
	}
	if info.ASNCountryMismatch() {
		t.Fatal("US IP in US ASN must not mismatch")
	}
}

func TestAdvisoryListingNeverFlags(t *testing.T) {
	info := &IPInfo{GeoOK: true, Country: "DE", ISP: "Example ISP",
		Listed: []string{"noptr.spamrats.com", "ips.backscatterer.org"}}
	if info.FlaggedListing() {
		t.Fatal("advisory listings must not flag")
	}
	if got := Classify(info); got != ClassResidential {
		t.Fatalf("advisory-only residential IP classified %s", got)
	}
	if kinds := info.ListedKinds(); len(kinds) != 1 || kinds[0] != DNSBLAdvisory {
		t.Fatalf("kinds = %v", kinds)
	}
	info.Listed = append(info.Listed, "tor.dan.me.uk")
	if !info.FlaggedListing() || Classify(info) != ClassFlagged {
		t.Fatal("proxy (Tor exit) listing must flag")
	}
}

func TestDNSBLKindsAndDefaults(t *testing.T) {
	cases := map[string]string{
		"bl.spamcop.net": DNSBLAbuse, "bl.blocklist.de": DNSBLAbuse,
		"dnsbl.dronebl.org": DNSBLProxy, "tor.dan.me.uk": DNSBLProxy,
		"noptr.spamrats.com": DNSBLAdvisory, "dyna.spamrats.com": DNSBLAdvisory,
		"auth.spamrats.com": DNSBLAbuse, "unknown.example": DNSBLAbuse,
	}
	for zone, want := range cases {
		if got := DNSBLKindOf(zone); got != want {
			t.Fatalf("%s kind = %s, want %s", zone, got, want)
		}
	}
}

func TestASNCountryMismatchSignal(t *testing.T) {
	info := &IPInfo{GeoOK: true, Country: "JP", ASNCountry: "US"}
	if !info.ASNCountryMismatch() {
		t.Fatal("JP IP in US ASN should signal mismatch")
	}
	// Signal only: classification is unaffected.
	if got := Classify(info); got != ClassResidential {
		t.Fatalf("mismatch must not change class, got %s", got)
	}
	if cc := parseASNCountry([]string{"14618 | US | arin | 2004-08-03 | AMAZON"}); cc != "US" {
		t.Fatalf("parseASNCountry = %q", cc)
	}
	if asnNumber("AS14618 Amazon.com, Inc.") != "14618" || asnNumber("Amazon") != "" {
		t.Fatal("asnNumber parsing wrong")
	}
}

func TestGeoClientFillsASNCountry(t *testing.T) {
	var requests int32
	server := fakeGeoServer(t, "10", &requests)
	defer server.Close()
	store := OpenIntel(t.TempDir() + "/intel.json")
	client := &GeoClient{Endpoint: server.URL, AllowInsecureHTTP: true, MaxBatches: 2,
		LookupTXT: func(ctx context.Context, name string) ([]string, error) {
			if name != "AS1.asn.cymru.com" {
				t.Fatalf("unexpected TXT query %s", name)
			}
			return []string{"1 | DE | ripencc | 2000-01-01 | EXAMPLE"}, nil
		}}
	if _, err := client.Lookup(context.Background(), store, []string{"10.0.0.5"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if info := store.Data.IPs["10.0.0.5"]; info == nil || info.ASNCountry != "DE" || info.ASNCountryMismatch() {
		t.Fatalf("ASN country not filled: %+v", info)
	}
}
