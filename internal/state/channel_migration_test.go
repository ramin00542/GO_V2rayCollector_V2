package state

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestOpenMigratesChannelURLsToPlainNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configs.json")
	old := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	newer := old.Add(time.Hour)
	legacy := `{"current_day":"2026-12-20","entries":{"fp":{"value":"vless://a@b:443","protocol":"vless","fingerprint":"fp",
"first_seen_at":"` + old.Format(time.RFC3339) + `","last_seen_at":"` + newer.Format(time.RFC3339) + `",
"observations":{
"telegram:https://t.me/s/V2ray_Alpha":{"kind":"telegram","channel":"https://t.me/s/V2ray_Alpha","last_seen_at":"` + newer.Format(time.RFC3339) + `"},
"telegram:v2ray_alpha":{"kind":"telegram","channel":"v2ray_alpha","last_seen_at":"` + old.Format(time.RFC3339) + `"},
"subscription:":{"kind":"subscription","last_seen_at":"` + old.Format(time.RFC3339) + `"}}}}}`
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	observations := store.Data().Entries["fp"].Observations
	if len(observations) != 2 {
		t.Fatalf("observations = %#v; want the two telegram keys merged", observations)
	}
	got, ok := observations["telegram:v2ray_alpha"]
	if !ok || got.Channel != "v2ray_alpha" || !got.LastSeenAt.Equal(newer) {
		t.Fatalf("migrated observation = %#v (ok=%v); want plain name with the newest time", got, ok)
	}
	if _, ok := observations["subscription:"]; !ok {
		t.Fatal("subscription observation must be kept")
	}
}

func TestUpsertStoresPlainChannelName(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "configs.json"))
	if err != nil {
		t.Fatal(err)
	}
	config := domain.ParsedConfig{Value: "vless://a@b:443", Protocol: domain.ProtocolVLESS, Fingerprint: "fp"}
	store.Upsert(config, domain.SourceTelegram, "https://t.me/s/Some_Channel", time.Now())
	if _, ok := store.Data().Entries["fp"].Observations["telegram:some_channel"]; !ok {
		t.Fatalf("observations = %#v", store.Data().Entries["fp"].Observations)
	}
}
