package quality

import (
	"fmt"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func rankedOf(protocols ...domain.Protocol) []Ranked {
	out := make([]Ranked, 0, len(protocols))
	for index, protocol := range protocols {
		out = append(out, Ranked{Key: fmt.Sprintf("%03d", index), Protocol: protocol, Score: float64(1000 - index)})
	}
	return out
}

func mix(items []Ranked) map[string]int { return protocolCounts(items) }

func TestBalancedTopReservesAndCaps(t *testing.T) {
	// 30 shadowsocks rank above everything else.
	var protocols []domain.Protocol
	for i := 0; i < 30; i++ {
		protocols = append(protocols, domain.ProtocolShadowsocks)
	}
	for i := 0; i < 10; i++ {
		protocols = append(protocols, domain.ProtocolVLESS, domain.ProtocolVMess, domain.ProtocolTrojan)
	}
	ranked := rankedOf(protocols...)
	policy := domain.BalanceSettings{
		MinShare: map[string]float64{"vless": 0.25, "vmess": 0.15, "trojan": 0.15},
		MaxShare: map[string]float64{"ss": 0.4},
	}
	top := BalancedTop(ranked, 20, policy)
	if len(top) != 20 {
		t.Fatalf("len = %d", len(top))
	}
	got := mix(top)
	if got["vless"] < 5 || got["vmess"] < 3 || got["trojan"] < 3 {
		t.Fatalf("reserved slots not honoured: %v", got)
	}
	if got["ss"] > 8 {
		t.Fatalf("ss cap (40%% of 20 = 8) exceeded: %v", got)
	}
	for i := 1; i < len(top); i++ {
		if top[i-1].Key > top[i].Key {
			t.Fatal("result must keep the global best-first order")
		}
	}
}

func TestBalancedTopRelaxesCapInsteadOfShortList(t *testing.T) {
	ranked := rankedOf(domain.ProtocolShadowsocks, domain.ProtocolShadowsocks, domain.ProtocolShadowsocks, domain.ProtocolShadowsocks, domain.ProtocolVLESS)
	policy := domain.BalanceSettings{MaxShare: map[string]float64{"ss": 0.25}}
	if top := BalancedTop(ranked, 4, policy); len(top) != 4 {
		t.Fatalf("len = %d; the cap must be relaxed when nothing else is left", len(top))
	}
}

func TestBalancedTopDisabledIsPlainTop(t *testing.T) {
	off := false
	ranked := rankedOf(domain.ProtocolShadowsocks, domain.ProtocolShadowsocks, domain.ProtocolVLESS)
	top := BalancedTop(ranked, 2, domain.BalanceSettings{Enabled: &off, MinShare: map[string]float64{"vless": 0.5}})
	if mix(top)["ss"] != 2 {
		t.Fatalf("disabled balance must return the plain top: %v", mix(top))
	}
	if got := BalancedTop(ranked, 0, domain.BalanceSettings{}); got != nil {
		t.Fatal("size 0 returns nothing")
	}
	if got := BalancedTop(ranked, 10, domain.BalanceSettings{MinShare: map[string]float64{"vless": 0.5}}); len(got) != 3 {
		t.Fatal("a pool smaller than the list is returned whole")
	}
}

func TestBalancedTopReservedSlotsRequireQualityFloor(t *testing.T) {
	var protocols []domain.Protocol
	for i := 0; i < 30; i++ {
		protocols = append(protocols, domain.ProtocolShadowsocks)
	}
	protocols = append(protocols, domain.ProtocolTrojan, domain.ProtocolTrojan, domain.ProtocolTrojan)
	ranked := rankedOf(protocols...)
	// Trojan scores below the reserved floor: barely working.
	for i := 30; i < len(ranked); i++ {
		ranked[i].Score = 0.1
	}
	policy := domain.BalanceSettings{MinShare: map[string]float64{"trojan": 0.15}}
	top := BalancedTop(ranked, 20, policy)
	if mix(top)["trojan"] != 0 {
		t.Fatalf("weak trojan must not fill reserved slots: %v", mix(top))
	}
	short := BalanceShortfalls(ranked, 20, policy)
	if len(short) != 1 || short[0].Protocol != "trojan" || short[0].Reserved != 3 || short[0].Available != 0 {
		t.Fatalf("shortfall not reported: %+v", short)
	}
}

func TestBalanceShortfallsWhenPoolTooSmall(t *testing.T) {
	ranked := rankedOf(domain.ProtocolTrojan, domain.ProtocolTrojan)
	for i := range ranked {
		ranked[i].Score = 0.9
	}
	short := BalanceShortfalls(ranked, 200, domain.BalanceSettings{MinShare: map[string]float64{"trojan": 0.15, "hysteria2": 0.05}})
	if len(short) != 2 || short[0].Available != 0 || short[1].Reserved != 30 || short[1].Available != 2 {
		t.Fatalf("unexpected shortfalls: %+v", short)
	}
}
