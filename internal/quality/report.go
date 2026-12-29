package quality

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/mtproxy"
)

// Summary is everything the quality report shows.
type Summary struct {
	GeneratedAt time.Time
	Engine      string
	Candidates  int
	Tests       TestStats
	AI          AIStats
	Outputs     OutputStats
	GeoLookups  int
	// Cached IPs found in the public datacenter / VPN range lists.
	ListDatacenter int
	ListVPN        int
	// proxycheck.io lookups this run, and why some were skipped.
	RiskChecked  int
	RiskNote     string
	GeoNote      string
	DNSBLZones   []string
	DNSBLChecked int
	Removed      int
	Channels     []ChannelScore
	Disabled     []string
	Posted       bool
	Notes        []string
	TopCountries []string
	CDN          CDNStats
	MTProto      mtproxy.Stats
}

// WriteReport writes reports/quality.md.
func WriteReport(path string, s Summary, clean []CleanEntry) error {
	var b strings.Builder
	b.WriteString("# Quality Report\n\n")
	b.WriteString("Updated: `" + s.GeneratedAt.UTC().Format(time.RFC3339) + "`\n\n")
	b.WriteString("> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.\n\n")
	b.WriteString("## Connectivity Tests\n\n| Metric | Value |\n|---|---:|\n")
	rows := [][2]string{
		{"Test engine", s.Engine},
		{"De-duplicated configs (24h)", fmt.Sprint(s.Candidates)},
		{"Tested this run", fmt.Sprint(s.Tests.Tested)},
		{"Working this run", fmt.Sprint(s.Tests.Working)},
		{"Unsupported (skipped)", fmt.Sprint(s.Tests.Unsupported)},
		{"Not reached (time budget)", fmt.Sprint(s.Tests.Skipped)},
		{"Test duration", s.Tests.Duration.Round(time.Second).String()},
		{"Working configs (recent)", fmt.Sprint(s.Outputs.Working)},
		{"Removed after consecutive failures", fmt.Sprint(s.Removed)},
		{"Countries (working, by exit IP)", fmt.Sprint(s.Outputs.Countries)},
	}
	for _, row := range rows {
		b.WriteString(fmt.Sprintf("| %s | `%s` |\n", row[0], row[1]))
	}
	sizes := make([]int, 0, len(s.Outputs.Best))
	for size := range s.Outputs.Best {
		sizes = append(sizes, size)
	}
	sort.Ints(sizes)
	for _, size := range sizes {
		b.WriteString(fmt.Sprintf("| best_%d entries | `%d` %s |\n", size, s.Outputs.Best[size], formatMix(s.Outputs.BestByProtocol[size])))
		if shape, ok := s.Outputs.BestShape[size]; ok && shape.Total > 0 {
			b.WriteString(fmt.Sprintf("| best_%d shape | reality %d (%d%%), port 443 %d (%d%%), raw IP %d (%d%%) |\n",
				size,
				shape.Reality, shape.Reality*100/shape.Total,
				shape.Port443, shape.Port443*100/shape.Total,
				shape.RawIP, shape.RawIP*100/shape.Total))
		}
	}
	if len(s.Outputs.WorkingByProtocol) > 0 {
		b.WriteString(fmt.Sprintf("| Working protocol mix | `%d` %s |\n", s.Outputs.Working, formatMix(s.Outputs.WorkingByProtocol)))
	}
	for _, note := range s.Outputs.BalanceNotes {
		b.WriteString(fmt.Sprintf("| Protocol balance | %s |\n", note))
	}
	if len(s.TopCountries) > 0 {
		b.WriteString("\nTop countries among working configs: " + strings.Join(s.TopCountries, ", ") + "\n")
	}

	b.WriteString("\n## 🧼 Clean IP\n\n")
	b.WriteString("Clean = working + no abuse/proxy DNSBL listing (advisory listings are reported, not dirty) + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked, never labelled residential.\n\n")
	if len(s.DNSBLZones) == 0 {
		b.WriteString("DNSBL zones checked: none answered this run, so no IP could be confirmed clean.\n\n")
	} else {
		kinds := make([]string, 0, len(s.DNSBLZones))
		for _, zone := range s.DNSBLZones {
			kinds = append(kinds, zone+" ("+DNSBLKindOf(zone)+")")
		}
		b.WriteString("DNSBL zones checked: `" + strings.Join(kinds, "`, `") + "`\n\n")
	}
	b.WriteString(fmt.Sprintf("Clean configs: `%d` on `%d` IPs.\n\n", s.Outputs.Clean, s.Outputs.CleanIPs))
	if len(clean) > 0 {
		b.WriteString("| IP | Country | ISP | Latency | Type |\n|---|---|---|---:|---|\n")
		for index, entry := range clean {
			if index >= 20 {
				break
			}
			kind := "residential/business"
			if entry.Hosting {
				kind = "hosting"
			}
			b.WriteString(fmt.Sprintf("| `%s` | %s %s | %s | `%dms` | %s |\n", entry.IP, linkinfo.Flag(entry.Country), entry.Country, sanitize(entry.ISP), entry.LatencyMs, kind))
		}
	}

	b.WriteString("\n## 🏠 Exit IP, Residential and AI\n\n")
	b.WriteString("Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).\n\n")
	b.WriteString("| Metric | Value |\n|---|---:|\n")
	for _, row := range [][2]string{
		{"Exit IP lookups this run", fmt.Sprintf("%d of %d", s.Tests.ExitFound, s.Tests.ExitChecked)},
		{"Working configs with a known exit IP", fmt.Sprint(s.Outputs.ExitKnown)},
		{"Residential exits", fmt.Sprint(s.Outputs.Classes[ClassResidential])},
		{"Datacenter exits", fmt.Sprint(s.Outputs.Classes[ClassDatacenter])},
		{"Flagged exits (proxy/VPN list/DNSBL)", fmt.Sprint(s.Outputs.Classes[ClassFlagged])},
		{"Cached IPs in public datacenter / VPN range lists", fmt.Sprintf("%d / %d", s.ListDatacenter, s.ListVPN)},
		{"Clean residential configs", fmt.Sprintf("%d on %d IPs", s.Outputs.Residential, s.Outputs.ResidentialIPs)},
		{"AI checks this run", fmt.Sprintf("%d (ok %d, blocked %d, unknown %d, tunnel failed %d, not reached %d)", s.AI.Checked, s.AI.OK, s.AI.Blocked, s.AI.Unknown, s.AI.Failed, s.AI.Skipped)},
		{"ai_ok configs", fmt.Sprint(s.Outputs.AIOK)},
		{"Strict tier (residential + range lists + clean + all AI probes + stable + risk check)", fmt.Sprintf("%d on %d IPs", s.Outputs.Strict, s.Outputs.StrictIPs)},
		{"proxycheck.io risk lookups this run", riskRow(s)},
		{"Low ping list", fmt.Sprint(s.Outputs.LowPing)},
		{"Iran tier (estimated reachability)", fmt.Sprintf("%d published of %d eligible", s.Outputs.Iran, s.Outputs.IranEligible)},
		{"Fast tier (latency <= 250ms, stable)", fmt.Sprintf("%d published of %d eligible", s.Outputs.Fast, s.Outputs.FastEligible)},
		{"Secure tier (verified TLS/Reality, no allowInsecure)", fmt.Sprintf("%d published of %d eligible", s.Outputs.Secure, s.Outputs.SecureEligible)},
		{"Clash profile validation", profileValidation(s.Outputs, "clash")},
		{"sing-box profile validation", profileValidation(s.Outputs, "singbox")},
		{"Telegram MTProto proxies", fmt.Sprintf("%d working of %d tested (%d found)", s.MTProto.Working, s.MTProto.Tested, s.MTProto.Found)},
	} {
		b.WriteString(fmt.Sprintf("| %s | `%s` |\n", row[0], row[1]))
	}

	if s.CDN.Ran {
		b.WriteString("\n## ☁️ Cloudflare Clean IPs\n\n")
		b.WriteString("Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.\n\n")
		b.WriteString("| Metric | Value |\n|---|---:|\n")
		for _, row := range [][2]string{
			{"IPs sampled", fmt.Sprint(s.CDN.Sampled)},
			{"Clean IPs kept", fmt.Sprint(s.CDN.Clean)},
			{"CDN-fronted base configs", fmt.Sprint(s.CDN.Bases)},
			{"Variants tested / working", fmt.Sprintf("%d / %d", s.CDN.Variants, s.CDN.Working)},
			{"Duration", s.CDN.Duration.Round(time.Second).String()},
		} {
			b.WriteString(fmt.Sprintf("| %s | `%s` |\n", row[0], row[1]))
		}
	}

	b.WriteString("\n## 📡 Telegram Channel Quality\n\n")
	if len(s.Channels) == 0 {
		b.WriteString("No channel data yet.\n")
	} else {
		b.WriteString("| Channel | Enabled | Tested | Working | Ratio |\n|---|---|---:|---:|---:|\n")
		for _, channel := range s.Channels {
			enabled := "yes"
			if !channel.Enabled || channel.Disabled {
				enabled = "no"
			}
			b.WriteString(fmt.Sprintf("| `%s` | %s | `%d` | `%d` | `%.0f%%` |\n", channel.Name, enabled, channel.Tested, channel.Working, channel.Ratio*100))
		}
	}
	if len(s.Disabled) > 0 {
		b.WriteString("\nAuto-disabled this run: `" + strings.Join(s.Disabled, "`, `") + "` (re-enable with `go run ./cmd/v2collector reenable-channels`).\n")
	}
	if len(s.Notes) > 0 {
		b.WriteString("\n## Notes\n\n")
		for _, note := range s.Notes {
			b.WriteString("- " + note + "\n")
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}

// formatMix renders a protocol mix as "(vless 13, ss 8, ...)".
func formatMix(counts map[string]int) string {
	if len(counts) == 0 {
		return ""
	}
	protocols := make([]string, 0, len(counts))
	for protocol := range counts {
		protocols = append(protocols, protocol)
	}
	sort.Slice(protocols, func(i, j int) bool {
		if counts[protocols[i]] != counts[protocols[j]] {
			return counts[protocols[i]] > counts[protocols[j]]
		}
		return protocols[i] < protocols[j]
	})
	parts := make([]string, 0, len(protocols))
	for _, protocol := range protocols {
		parts = append(parts, fmt.Sprintf("%s %d", protocol, counts[protocol]))
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// profileValidation describes whether the real client binary validated
// the profiles this run and how many configs it rejected.
func profileValidation(outputs OutputStats, format string) string {
	if !outputs.ProfileValidated[format] {
		return "not run (client binary not available)"
	}
	return fmt.Sprintf("validated with the real client binary, %d config(s) dropped", outputs.ProfileDropped[format])
}

func riskRow(s Summary) string {
	if s.RiskNote != "" {
		return fmt.Sprintf("%d (%s)", s.RiskChecked, s.RiskNote)
	}
	return fmt.Sprintf("%d", s.RiskChecked)
}
