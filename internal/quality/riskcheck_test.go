package quality

import (
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestParseRiskResponse(t *testing.T) {
	body := []byte(`{"status":"ok","1.2.3.4":{"type":"Residential","risk":10,"proxy":"no","vpn":"no"},
		"5.6.7.8":{"type":"Hosting","risk":73,"proxy":"no","vpn":"yes","attack history":{"Total":4}}}`)
	got, err := ParseRiskResponse(body, []string{"1.2.3.4", "5.6.7.8", "9.9.9.9"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["1.2.3.4"].Type != "Residential" || !got["5.6.7.8"].VPN || got["5.6.7.8"].Attacks != 4 {
		t.Fatalf("parsed: %+v", got)
	}
	if _, err := ParseRiskResponse([]byte(`{"status":"denied","message":"1000 free queries exhausted"}`), nil); err == nil {
		t.Fatal("denied must be an error")
	}
}

func TestRiskPassed(t *testing.T) {
	now := time.Date(2026, 12, 29, 7, 0, 0, 0, time.UTC)
	r := domain.QualitySettings{}.WithDefaults().RiskCheck
	ok := &IPInfo{RiskType: "Residential", Risk: 10, RiskAt: now}
	if !RiskPassed(ok, r, now) {
		t.Fatal("residential low risk must pass")
	}
	for name, info := range map[string]*IPInfo{
		"hosting": {RiskType: "Hosting", RiskAt: now},
		"vpn":     {RiskType: "Residential", RiskVPN: true, RiskAt: now},
		"risk":    {RiskType: "Wireless", Risk: 50, RiskAt: now},
		"attacks": {RiskType: "Residential", RiskAttacks: 1, RiskAt: now},
		"stale":   {RiskType: "Residential", RiskAt: now.Add(-7 * 24 * time.Hour)},
		"none":    {},
	} {
		if RiskPassed(info, r, now) {
			t.Fatalf("%s must fail", name)
		}
	}
}

func TestRiskBudget(t *testing.T) {
	now := time.Date(2026, 12, 29, 7, 0, 0, 0, time.UTC)
	r := domain.QualitySettings{}.WithDefaults().RiskCheck
	intel := &IntelStore{Data: IntelData{IPs: map[string]*IPInfo{}, RiskQuota: RiskQuota{Day: "2026-12-28", Used: 90}}}
	if got := riskBudget(intel, r, false, now); got != r.MaxPerRun || intel.Data.RiskQuota.Used != 0 {
		t.Fatalf("new day: %d %+v", got, intel.Data.RiskQuota)
	}
	intel.Data.RiskQuota.Used = 85
	if got := riskBudget(intel, r, false, now); got != 5 {
		t.Fatalf("near daily cap: %d", got)
	}
	if got := riskBudget(intel, r, true, now); got != r.MaxPerRun {
		t.Fatalf("with key: %d", got)
	}
}
