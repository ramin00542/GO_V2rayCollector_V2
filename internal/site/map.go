package site

import (
	"sort"
	"strings"
)

// MapCountry is one country shape on the world map. Count is the number
// of working configs whose exit IP is in the country (0 when none);
// Bin is the discrete choropleth step, 1..5 (0 when no configs):
// 1, 2-9, 10-49, 50-199, 200+. Discrete steps stay readable on the
// dark theme, where a continuous opacity ramp washed out.
type MapCountry struct {
	Code  string
	Name  string
	Count int
	Path  string
	Bin   int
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
		if country.Count > 0 {
			country.Bin = mapBin(country.Count)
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

// mapBin maps a working-config count to its choropleth step.
func mapBin(count int) int {
	switch {
	case count >= 200:
		return 5
	case count >= 50:
		return 4
	case count >= 10:
		return 3
	case count >= 2:
		return 2
	case count >= 1:
		return 1
	default:
		return 0
	}
}
