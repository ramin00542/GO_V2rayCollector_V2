package quality

import "strings"

// IP classes of an exit IP.
const (
	ClassUnknown     = "unknown"
	ClassResidential = "residential"
	ClassDatacenter  = "datacenter"
	ClassFlagged     = "flagged"
)

// geoFieldsVersion marks cache rows that include the "mobile" field; older
// rows are looked up again once.
const geoFieldsVersion = 3

// Classify returns the class of an IP from its ip-api.com fields and DNSBL
// answers:
//
//   - flagged: ip-api marks it as proxy/VPN/Tor, an abuse/proxy DNSBL
//     lists it, it is in a public VPN range list, or the risk check saw
//     VPN/proxy/attack history. Advisory DNSBL listings (no reverse DNS,
//     dynamic range, backscatter) never flag by themselves.
//   - residential: a mobile network, or neither hosting nor proxy; a
//     datacenter or abuse-flagged IP is never residential, even when the
//     mobile flag is set
//   - datacenter: a hosting/cloud range (ip-api, name keywords or a public
//     datacenter range list)
//   - unknown: no GeoIP answer yet
//
// datacenterKeywords also mark an IP as datacenter when its ISP, org or AS
// name contains one of them (ip-api's hosting flag misses many VPS hosts).
func Classify(info *IPInfo, datacenterKeywords ...string) string {
	if info == nil || !info.GeoOK {
		return ClassUnknown
	}
	if info.Proxy || info.FlaggedListing() || info.InVPNList ||
		info.RiskVPN || info.RiskProxy || info.RiskAttacks > 0 {
		return ClassFlagged
	}
	// A range in a public datacenter list is hosting even when ip-api
	// (or its mobile flag) says otherwise, and a hosting name beats the
	// mobile flag too: datacenter never becomes "residential clean".
	if info.InDatacenterList || info.Hosting || HostingName(info, datacenterKeywords) {
		return ClassDatacenter
	}
	if info.Mobile {
		return ClassResidential
	}
	return ClassResidential
}

// HostingName reports whether the ISP, org or AS name looks like a hosting
// provider.
func HostingName(info *IPInfo, keywords []string) bool {
	if info == nil || len(keywords) == 0 {
		return false
	}
	name := " " + strings.ToLower(info.ISP+" | "+info.Org+" | "+info.AS) + " "
	for _, keyword := range keywords {
		if keyword = strings.ToLower(keyword); keyword != "" && strings.Contains(name, keyword) {
			return true
		}
	}
	return false
}
