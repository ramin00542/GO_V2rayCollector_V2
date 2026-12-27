package site

import (
	"math"
	"sort"
	"strings"
)

// MapPoint is one country bubble on the world map: where it sits in the
// 1000x500 equirectangular viewBox and how big it is.
type MapPoint struct {
	Code  string
	Name  string
	Count int
	X     float64
	Y     float64
	R     float64
	// Anchor is the id of the country's subscription row.
	Anchor string
	// Label marks the biggest countries, named next to their bubble.
	Label bool
}

// countryCoords holds approximate country centroids (latitude, longitude)
// for the map. Only countries with working configs are drawn; a country
// missing here still appears in the country list under the map.
var countryCoords = map[string][2]float64{
	"AE": {24.2, 54.3}, "AL": {41.1, 20.1}, "AM": {40.3, 44.9}, "AR": {-38.4, -63.6},
	"AT": {47.6, 14.1}, "AU": {-25.3, 133.8}, "AZ": {40.1, 47.6}, "BD": {23.7, 90.4},
	"BE": {50.6, 4.6}, "BG": {42.8, 25.5}, "BH": {26.0, 50.6}, "BR": {-10.8, -52.9},
	"BY": {53.7, 27.9}, "CA": {57.0, -102.0}, "CH": {46.8, 8.2}, "CL": {-33.4, -70.7},
	"CN": {34.0, 108.0}, "CO": {3.4, -73.1}, "CY": {35.0, 33.0}, "CZ": {49.8, 15.5},
	"DE": {51.1, 10.4}, "DK": {56.3, 9.5}, "DZ": {28.0, 2.0}, "EE": {58.7, 25.0},
	"EG": {26.8, 30.8}, "ES": {40.2, -3.6}, "FI": {63.2, 25.7}, "FR": {46.7, 2.5},
	"GB": {54.0, -2.5}, "GE": {42.3, 43.7}, "GR": {39.1, 22.0}, "HK": {22.3, 114.2},
	"HR": {45.3, 16.4}, "HU": {47.2, 19.5}, "ID": {-2.2, 118.0}, "IE": {53.2, -8.2},
	"IL": {31.0, 34.9}, "IN": {21.1, 78.4}, "IQ": {33.2, 43.7}, "IR": {32.4, 53.7},
	"IS": {65.0, -18.7}, "IT": {42.8, 12.8}, "JO": {31.2, 36.6}, "JP": {37.5, 138.3},
	"KE": {0.5, 37.9}, "KH": {12.7, 104.9}, "KR": {36.4, 127.9}, "KW": {29.3, 47.5},
	"KZ": {48.2, 66.9}, "LB": {33.9, 35.9}, "LT": {56.0, 23.9}, "LU": {49.8, 6.1},
	"LV": {56.9, 24.6}, "MA": {31.8, -6.0}, "MD": {47.4, 28.4}, "ME": {42.8, 19.2},
	"MK": {41.6, 21.7}, "MX": {23.9, -102.6}, "MY": {4.2, 102.2}, "NG": {9.6, 7.5},
	"NL": {52.2, 5.3}, "NO": {64.6, 11.5}, "NP": {28.4, 84.1}, "NZ": {-41.8, 172.8},
	"OM": {21.5, 57.0}, "PE": {-9.2, -75.0}, "PH": {12.9, 121.8}, "PK": {30.4, 69.3},
	"PL": {52.1, 19.4}, "PT": {39.6, -8.0}, "QA": {25.3, 51.2}, "RO": {45.9, 25.0},
	"RS": {44.0, 20.8}, "RU": {60.0, 90.0}, "SA": {24.6, 45.1}, "SE": {62.2, 15.0},
	"SG": {1.35, 103.8}, "SI": {46.1, 14.8}, "SK": {48.7, 19.6}, "TH": {15.9, 101.0},
	"TJ": {38.9, 71.3}, "TM": {39.1, 59.4}, "TN": {33.9, 9.6}, "TR": {39.0, 35.2},
	"TW": {23.7, 121.0}, "UA": {49.0, 31.5}, "US": {39.8, -98.6}, "UZ": {41.4, 64.6},
	"VN": {15.9, 108.3}, "ZA": {-29.0, 24.7},
}

// mapPoints turns the working-by-country subscription rows into map
// bubbles, biggest first. Radius grows with the square root of the count
// so a country with 900 configs does not swallow the map.
func mapPoints(sections []Section) []MapPoint {
	var points []MapPoint
	max := 0
	for _, section := range sections {
		if section.ID != "countries" {
			continue
		}
		for _, link := range section.Links {
			rest, ok := strings.CutPrefix(link.Path, "output/working/countries/")
			if !ok {
				continue
			}
			code := strings.TrimSuffix(rest, "_base64.txt")
			coord, ok := countryCoords[code]
			if !ok || link.Count <= 0 {
				continue
			}
			if link.Count > max {
				max = link.Count
			}
			points = append(points, MapPoint{
				Code:   code,
				Name:   CountryName(code),
				Count:  link.Count,
				X:      (coord[1] + 180) / 360 * 1000,
				Y:      (90 - coord[0]) / 180 * 500,
				Anchor: link.ID,
			})
		}
	}
	for i := range points {
		points[i].R = 3.5 + 17*math.Sqrt(float64(points[i].Count)/float64(max))
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Count > points[j].Count })
	// Name only the biggest bubbles, and never two whose labels would
	// collide (the European cluster would otherwise be unreadable).
	labelled := 0
	for i := range points {
		if labelled >= 6 {
			break
		}
		collides := false
		for j := range points {
			if points[j].Label && math.Abs(points[j].X-points[i].X) < 70 && math.Abs(points[j].Y-points[i].Y) < 34 {
				collides = true
				break
			}
		}
		if !collides {
			points[i].Label = true
			labelled++
		}
	}
	return points
}
