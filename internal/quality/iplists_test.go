package quality

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestRangeSetContains(t *testing.T) {
	set, err := ParseRanges(strings.NewReader("# comment\n10.0.0.0/24\n10.0.1.0/24 ; merged\n192.0.2.7\n2001:db8::/32\nbad\n"))
	if err != nil {
		t.Fatal(err)
	}
	if set.Len() != 2 {
		t.Fatalf("ranges: %d", set.Len())
	}
	for ip, want := range map[string]bool{
		"10.0.0.0": true, "10.0.1.255": true, "10.0.2.0": false, "192.0.2.7": true,
		"192.0.2.8": false, "::ffff:10.0.0.5": true, "2001:db8::1": false, "x": false,
	} {
		if got := set.Contains(ip); got != want {
			t.Errorf("%s: got %v want %v", ip, got, want)
		}
	}
}

func TestFetchRangesFailsOnBadList(t *testing.T) {
	client := &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) {
		if strings.Contains(r.URL.Path, "missing") {
			return 404, ""
		}
		return 200, "10.0.0.0/8\n"
	})}
	if _, err := FetchRanges(context.Background(), client, []string{"https://l.test/a", "https://l.test/missing"}); err == nil {
		t.Fatal("a missing list must fail the whole fetch")
	}
	set, err := FetchRanges(context.Background(), client, []string{"https://l.test/a"})
	if err != nil || !set.Contains("10.1.2.3") {
		t.Fatalf("fetch: %v", err)
	}
}

func TestClassifyUsesRangeLists(t *testing.T) {
	base := IPInfo{GeoOK: true, ISP: "Home ISP", Mobile: true}
	dc, vpn := base, base
	dc.InDatacenterList = true
	vpn.InVPNList = true
	if got := Classify(&base); got != ClassResidential {
		t.Fatalf("base: %s", got)
	}
	if got := Classify(&dc); got != ClassDatacenter {
		t.Fatalf("datacenter list: %s", got)
	}
	if got := Classify(&vpn); got != ClassFlagged {
		t.Fatalf("vpn list: %s", got)
	}
}

func TestStable(t *testing.T) {
	record := func(results ...bool) *Record {
		r := &Record{}
		for i, ok := range results {
			r.History = append(r.History, Result{At: int64(i + 1), OK: ok})
		}
		return r
	}
	cases := []struct {
		r    *Record
		want bool
	}{
		{record(true, true), false},
		{record(true, true, true), true},
		{record(true, true, false), false},
		{record(false, true, true, true), false}, // 75% < 90%
		{record(false, true, true, true, true, true, true, true, true, true), true},
	}
	for i, c := range cases {
		if got := Stable(c.r, 3, 0.9); got != c.want {
			t.Errorf("case %d: got %v", i, got)
		}
	}
}

func TestAIHeaderBlockedAndAllProbes(t *testing.T) {
	client := &http.Client{Transport: routeTransport(func(r *http.Request) (int, string) { return 403, "Just a moment..." })}
	probe := domain.AIProbe{Name: "web", URL: "https://web.test/", OKStatus: []int{200}, BlockedHeaders: map[string]string{"cf-mitigated": "challenge"}}
	// routeTransport sets no header: not blocked by header, 403 is unknown.
	if got := EvaluateAIProbe(context.Background(), client, probe); got != AIUnknown {
		t.Fatalf("no header: %s", got)
	}
	header := http.Header{}
	header.Set("Cf-Mitigated", "Challenge")
	if !headerBlocked(probe.BlockedHeaders, header) {
		t.Fatal("challenge header must block")
	}
	settings := domain.AICheckSettings{Probes: []domain.AIProbe{{Name: "a"}, {Name: "b"}}}
	if AllProbesOK(map[string]string{"a": AIOK}, settings) || !AllProbesOK(map[string]string{"a": AIOK, "b": AIOK}, settings) {
		t.Fatal("AllProbesOK")
	}
}
