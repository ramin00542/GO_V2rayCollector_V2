package quality

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// RiskClient looks up exit IPs on proxycheck.io (anonymous, or with a free
// key) and caches the verdict on the IP's intel record.
type RiskClient struct {
	Endpoint string
	Key      string
	HTTP     *http.Client
}

// RiskVerdict is the part of a proxycheck.io answer the strict tier uses.
type RiskVerdict struct {
	Type    string
	Risk    int
	VPN     bool
	Proxy   bool
	Attacks int
}

// Lookup fetches verdicts for ips in one request and stores them in intel.
// It returns how many IPs got a verdict.
func (c *RiskClient) Lookup(ctx context.Context, intel *IntelStore, ips []string, now time.Time) (int, error) {
	if len(ips) == 0 {
		return 0, nil
	}
	verdicts, err := c.fetch(ctx, ips)
	if err != nil {
		return 0, err
	}
	done := 0
	for ip, v := range verdicts {
		info := intel.Data.IPs[ip]
		if info == nil {
			info = &IPInfo{}
			intel.Data.IPs[ip] = info
		}
		info.RiskType, info.Risk, info.RiskVPN, info.RiskProxy, info.RiskAttacks = v.Type, v.Risk, v.VPN, v.Proxy, v.Attacks
		info.RiskAt = now
		done++
	}
	return done, nil
}

func (c *RiskClient) fetch(ctx context.Context, ips []string) (map[string]RiskVerdict, error) {
	query := url.Values{"vpn": {"3"}, "asn": {"1"}, "risk": {"2"}}
	if c.Key != "" {
		query.Set("key", c.Key)
	}
	endpoint := strings.TrimRight(c.Endpoint, "/") + "/?" + query.Encode()
	form := url.Values{"ips": {strings.Join(ips, ",")}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "GO_V2rayCollector_V2 (+https://github.com/ramin00542/v2ray-configs)")
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("proxycheck: HTTP %d", resp.StatusCode)
	}
	return ParseRiskResponse(body, ips)
}

// ParseRiskResponse reads a proxycheck.io v2 answer for the given ips. A
// status of "denied" or "error" (quota used up, bad key) is an error; a
// "warning" still carries usable results.
func ParseRiskResponse(body []byte, ips []string) (map[string]RiskVerdict, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("proxycheck: %w", err)
	}
	var status, message string
	_ = json.Unmarshal(raw["status"], &status)
	_ = json.Unmarshal(raw["message"], &message)
	if status == "denied" || status == "error" {
		return nil, fmt.Errorf("proxycheck: %s: %s", status, message)
	}
	out := map[string]RiskVerdict{}
	for _, ip := range ips {
		entry, ok := raw[ip]
		if !ok {
			continue
		}
		var item struct {
			Type    string          `json:"type"`
			Risk    int             `json:"risk"`
			VPN     string          `json:"vpn"`
			Proxy   string          `json:"proxy"`
			Attacks map[string]int  `json:"attack history"`
			Extra   json.RawMessage `json:"-"`
		}
		if err := json.Unmarshal(entry, &item); err != nil {
			continue
		}
		v := RiskVerdict{Type: item.Type, Risk: item.Risk, VPN: item.VPN == "yes", Proxy: item.Proxy == "yes"}
		if total, ok := item.Attacks["Total"]; ok {
			v.Attacks = total
		}
		out[ip] = v
	}
	return out, nil
}

// RiskFresh reports whether info carries a verdict newer than ttl.
func RiskFresh(info *IPInfo, ttl time.Duration, now time.Time) bool {
	return info != nil && !info.RiskAt.IsZero() && now.Sub(info.RiskAt) <= ttl
}

// RiskPassed reports whether a fresh verdict says a home or mobile line
// with no VPN or proxy flag, no attack history and a low risk score.
func RiskPassed(info *IPInfo, r domain.RiskCheckSettings, now time.Time) bool {
	if !RiskFresh(info, 2*time.Duration(r.CacheTTLHours)*time.Hour, now) {
		return false
	}
	if info.RiskVPN || info.RiskProxy || info.RiskAttacks > 0 || info.Risk > r.MaxRisk {
		return false
	}
	for _, t := range r.AllowedTypes {
		if strings.EqualFold(t, info.RiskType) {
			return true
		}
	}
	return false
}

// riskBudget is how many lookups this run may spend, given the per-run cap
// and what is left of the daily limit (which resets each UTC day).
func riskBudget(intel *IntelStore, r domain.RiskCheckSettings, hasKey bool, now time.Time) int {
	day := now.UTC().Format("2006-01-02")
	if intel.Data.RiskQuota.Day != day {
		intel.Data.RiskQuota = RiskQuota{Day: day}
	}
	limit := r.DailyLimit
	if hasKey {
		limit = r.DailyLimitKey
	}
	left := limit - intel.Data.RiskQuota.Used
	if left > r.MaxPerRun {
		left = r.MaxPerRun
	}
	if left < 0 {
		left = 0
	}
	return left
}
