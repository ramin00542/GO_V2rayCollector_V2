package quality

import (
	"math"
	"sort"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// BalancedTop picks size items from ranked (already in best-first order)
// while honouring the protocol balance policy:
//
//  1. every protocol with a minimum share first gets its reserved slots
//     (floor(share*size), at least one), filled with its own best items;
//  2. the remaining slots are filled in ranked order, skipping a protocol
//     once it reaches its maximum share (ceil(share*size));
//  3. farm diversity caps (see ranking.go) bound how many slots one
//     /24, one port+provider or one shared credential may take, in the
//     reserved phase as well as the fill;
//  4. only if slots are still empty (not enough other protocols, or the
//     whole pool is one farm) the caps relax step by step, so a list is
//     never shorter than the working pool allows.
//
// Reserved slots additionally require a minimum quality score, so a
// barely-working config never enters a best list just to fill a
// protocol quota; unfilled reservations are reported by
// BalanceShortfalls instead. The fill phase is unaffected.
//
// The result keeps the global best-first order. Protocols are the short
// names used in file names (vless, vmess, trojan, ss, hysteria2, tuic).
// reservedScoreFloor is the minimum quality score (0..1, see
// Record.Score) a config needs to claim a reserved protocol slot.
const reservedScoreFloor = 0.35

func BalancedTop(ranked []Ranked, size int, policy domain.BalanceSettings) []Ranked {
	if size <= 0 {
		return nil
	}
	ranked = uniqueServers(uniqueRanked(ranked))
	if len(ranked) <= size {
		return append([]Ranked(nil), ranked...)
	}
	if !domain.On(policy.Enabled) {
		// Protocol balance off still keeps the farm caps: one operator
		// must not fill the list just because balancing is disabled.
		return diverseTop(ranked, size)
	}
	chosen := make([]bool, len(ranked))
	counts := map[string]int{}
	total := 0
	tracker := newDiversityTracker(size)
	take := func(index int) {
		chosen[index] = true
		counts[linkinfo.ShortProtocol(ranked[index].Protocol)]++
		tracker.take(ranked[index])
		total++
	}

	// 1. Reserved slots, in a fixed protocol order for stable output.
	protocols := make([]string, 0, len(policy.MinShare))
	for protocol := range policy.MinShare {
		protocols = append(protocols, protocol)
	}
	sort.Strings(protocols)
	for _, protocol := range protocols {
		share := policy.MinShare[protocol]
		if share <= 0 {
			continue
		}
		reserved := int(math.Floor(share * float64(size)))
		if reserved < 1 {
			reserved = 1
		}
		for index := range ranked {
			if total >= size || counts[protocol] >= reserved {
				break
			}
			if !chosen[index] && ranked[index].Score >= reservedScoreFloor && tracker.canTake(ranked[index], 0) && linkinfo.ShortProtocol(ranked[index].Protocol) == protocol {
				take(index)
			}
		}
	}

	// 2. Fill in ranked order under the caps.
	capFor := func(protocol string) int {
		share, ok := policy.MaxShare[protocol]
		if !ok || share <= 0 || share >= 1 {
			return size
		}
		limit := int(math.Ceil(share * float64(size)))
		if limit < 1 {
			limit = 1
		}
		return limit
	}
	// 2b/3. Fill under the protocol caps, relaxing the farm caps step
	// by step; then relax the protocol caps too, rather than return a
	// short list.
	for relax := 0; relax <= 3 && total < size; relax++ {
		for index := range ranked {
			if total >= size {
				break
			}
			protocol := linkinfo.ShortProtocol(ranked[index].Protocol)
			if !chosen[index] && counts[protocol] < capFor(protocol) && tracker.canTake(ranked[index], relax) {
				take(index)
			}
		}
	}
	for relax := 0; relax <= 3 && total < size; relax++ {
		for index := range ranked {
			if total >= size {
				break
			}
			if !chosen[index] && tracker.canTake(ranked[index], relax) {
				take(index)
			}
		}
	}

	out := make([]Ranked, 0, total)
	for index, item := range ranked {
		if chosen[index] {
			out = append(out, item)
		}
	}
	return out
}

// BalanceShortfall explains one protocol whose reserved share could
// not be filled in a best list.
type BalanceShortfall struct {
	Protocol  string
	Reserved  int // slots the policy wanted
	Available int // working configs of the protocol above the quality floor
}

// BalanceShortfalls reports, for a best list of the given size, every
// minimum-share protocol that cannot fill its reservation from the
// working pool, so the quality report can say why the mix is skewed
// instead of silently shipping it.
func BalanceShortfalls(ranked []Ranked, size int, policy domain.BalanceSettings) []BalanceShortfall {
	if size <= 0 || !domain.On(policy.Enabled) {
		return nil
	}
	var out []BalanceShortfall
	for protocol, share := range policy.MinShare {
		if share <= 0 {
			continue
		}
		reserved := int(math.Floor(share * float64(size)))
		if reserved < 1 {
			reserved = 1
		}
		available := 0
		for _, item := range ranked {
			if item.Score >= reservedScoreFloor && linkinfo.ShortProtocol(item.Protocol) == protocol {
				available++
			}
		}
		if available < reserved {
			out = append(out, BalanceShortfall{Protocol: protocol, Reserved: reserved, Available: available})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Protocol < out[j].Protocol })
	return out
}
