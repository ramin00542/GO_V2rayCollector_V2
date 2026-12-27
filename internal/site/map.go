package site

import (
	"math"
	"sort"
	"strings"
)

// MapCountry is one country shape on the world map. Count is the number
// of working configs whose exit IP is in the country (0 when none);
// Intensity is the choropleth fill strength, 0..1.
type MapCountry struct {
	Code      string
	Name      string
	Count     int
	Path      string
	Intensity float64
	// Anchor is the id of the country's subscription row, empty when the
	// country has no working configs.
	Anchor string
}

// mapCountries builds the choropleth: every country outline from
// worldPaths, coloured by its working-config count. It also returns the
// countries that have configs, biggest first, for the list under the map.
func mapCountries(sections []Section) (all, withConfigs []MapCountry) {
	counts := map[string]int{}
	anchors := map[string]string{}
	max := 0
	for _, section := range sections {
		if section.ID != "countries" {
			continue
		}
		for _, link := range section.Links {
			rest, ok := strings.CutPrefix(link.Path, "output/working/countries/")
			if !ok || link.Count <= 0 {
				continue
			}
			code := strings.TrimSuffix(rest, "_base64.txt")
			counts[code] = link.Count
			anchors[code] = link.ID
			if link.Count > max {
				max = link.Count
			}
		}
	}
	codes := make([]string, 0, len(worldPaths))
	for code := range worldPaths {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	for _, code := range codes {
		country := MapCountry{
			Code:   code,
			Name:   CountryName(code),
			Count:  counts[code],
			Path:   worldPaths[code],
			Anchor: anchors[code],
		}
		if country.Count > 0 && max > 0 {
			// Square-root scale so the biggest country does not wash
			// out the rest; floor keeps single-config countries visible.
			country.Intensity = 0.22 + 0.78*math.Sqrt(float64(country.Count)/float64(max))
			withConfigs = append(withConfigs, country)
		}
		all = append(all, country)
	}
	sort.Slice(withConfigs, func(i, j int) bool {
		if withConfigs[i].Count != withConfigs[j].Count {
			return withConfigs[i].Count > withConfigs[j].Count
		}
		return withConfigs[i].Code < withConfigs[j].Code
	})
	return all, withConfigs
}
