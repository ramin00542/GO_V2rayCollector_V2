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
//  3. only if slots are still empty (not enough other protocols) the cap
//     is relaxed, so a list is never shorter than the working pool allows.
//
// The result keeps the global best-first order. Protocols are the short
// names used in file names (vless, vmess, trojan, ss, hysteria2, tuic).
func BalancedTop(ranked []Ranked, size int, policy domain.BalanceSettings) []Ranked {
	if size <= 0 {
		return nil
	}
	if !domain.On(policy.Enabled) || len(ranked) <= size {
		if len(ranked) > size {
			return append([]Ranked(nil), ranked[:size]...)
		}
		return append([]Ranked(nil), ranked...)
	}
	chosen := make([]bool, len(ranked))
	counts := map[string]int{}
	total := 0
	take := func(index int) {
		chosen[index] = true
		counts[linkinfo.ShortProtocol(ranked[index].Protocol)]++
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
			if !chosen[index] && linkinfo.ShortProtocol(ranked[index].Protocol) == protocol {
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
	for index := range ranked {
		if total >= size {
			break
		}
		protocol := linkinfo.ShortProtocol(ranked[index].Protocol)
		if !chosen[index] && counts[protocol] < capFor(protocol) {
			take(index)
		}
	}
	// 3. Relax the caps rather than return a short list.
	for index := range ranked {
		if total >= size {
			break
		}
		if !chosen[index] {
			take(index)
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
