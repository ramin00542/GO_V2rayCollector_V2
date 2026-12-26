package quality

// IP classes of an exit IP.
const (
	ClassUnknown     = "unknown"
	ClassResidential = "residential"
	ClassDatacenter  = "datacenter"
	ClassFlagged     = "flagged"
)

// geoFieldsVersion marks cache rows that include the "mobile" field; older
// rows are looked up again once.
const geoFieldsVersion = 2

// Classify returns the class of an IP from its ip-api.com fields and DNSBL
// answers:
//
//   - flagged: ip-api marks it as proxy/VPN/Tor, or a DNSBL lists it
//   - residential: a mobile network, or neither hosting nor proxy
//   - datacenter: a hosting/cloud range
//   - unknown: no GeoIP answer yet
func Classify(info *IPInfo) string {
	if info == nil || !info.GeoOK {
		return ClassUnknown
	}
	if info.Proxy || len(info.Listed) > 0 {
		return ClassFlagged
	}
	if info.Mobile || !info.Hosting {
		return ClassResidential
	}
	return ClassDatacenter
}
