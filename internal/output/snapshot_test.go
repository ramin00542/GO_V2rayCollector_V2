package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

func TestPublishSeparatesHTTPSAndTelegramProxy(t *testing.T) {
	now := time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)
	entries := []state.Entry{
		{Value: "https://proxy.example:443", Protocol: domain.ProtocolHTTPS, Fingerprint: "https", Observations: map[string]state.Observation{"telegram:x": {Kind: domain.SourceTelegram, Channel: "x", LastSeenAt: now}}},
		{Value: "tg://proxy?server=x&port=443&secret=a", Protocol: domain.ProtocolMTProto, Fingerprint: "mt", Observations: map[string]state.Observation{"telegram:x": {Kind: domain.SourceTelegram, Channel: "x", LastSeenAt: now}}},
		{Value: "vless://id@example.com:443?security=tls", Protocol: domain.ProtocolVLESS, Fingerprint: "vless", Observations: map[string]state.Observation{"telegram:x": {Kind: domain.SourceTelegram, Channel: "x", LastSeenAt: now}}},
	}
	root := filepath.Join(t.TempDir(), "temporary")
	start, end := DayBounds(now)
	if err := Publish(root, entries, start, end, SnapshotOptions{WritePerChannel: true, WriteProtocols: true, WriteCombined: true}); err != nil {
		t.Fatal(err)
	}
	https, err := os.ReadFile(filepath.Join(root, "telegram", "protocols", "https.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(https), "https://proxy.example") {
		t.Fatal("HTTPS config not in dedicated file")
	}
	mtproto, err := os.ReadFile(filepath.Join(root, "telegram", "telegram-proxies", "mtproto.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mtproto), "tg://proxy") {
		t.Fatal("MTProto config not in proxy file")
	}
	all, err := os.ReadFile(filepath.Join(root, "telegram_all.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(all), "vless://") || strings.Contains(string(all), "https://proxy") || strings.Contains(string(all), "tg://proxy") {
		t.Fatal("combined VPN file contains a non-VPN proxy or misses VLESS")
	}
}

func TestPublishDeduplicatesRenamedCopies(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	start, end := DayBounds(now)
	a := "trojan://pw@1.2.3.4:443?sni=a.example#first"
	b := "trojan://pw@1.2.3.4:443?sni=a.example#second-name"
	entries := []state.Entry{}
	for _, value := range []string{a, b} {
		entries = append(entries, state.Entry{Value: value, Protocol: domain.ProtocolTrojan, Fingerprint: value, LastSeenAt: now,
			Observations: map[string]state.Observation{"s": {Kind: domain.SourceSubscription, LastSeenAt: now}}})
	}
	if err := Publish(root, entries, start, end, SnapshotOptions{WriteCombined: true, WriteProtocols: true}); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(root, "subscription_all.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(string(content)), "\n"); len(lines) != 1 {
		t.Fatalf("renamed copies must be listed once: %v", lines)
	}
}

func TestPublishPerChannelFolderUsesPlainName(t *testing.T) {
	now := time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)
	entries := []state.Entry{
		{Value: "vless://id@example.com:443?security=tls", Protocol: domain.ProtocolVLESS, Fingerprint: "a", Observations: map[string]state.Observation{
			"telegram:legacy": {Kind: domain.SourceTelegram, Channel: "https://t.me/s/Legacy_Name", LastSeenAt: now},
			"telegram:evil":   {Kind: domain.SourceTelegram, Channel: "../../escape", LastSeenAt: now},
		}},
	}
	root := filepath.Join(t.TempDir(), "temporary")
	start, end := DayBounds(now)
	if err := Publish(root, entries, start, end, SnapshotOptions{WritePerChannel: true, WriteProtocols: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "telegram", "channels", "legacy_name", "vless.txt")); err != nil {
		t.Fatalf("plain channel folder missing: %v", err)
	}
	dirs, err := os.ReadDir(filepath.Join(root, "telegram", "channels"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 {
		t.Fatalf("channel folders = %d; want only legacy_name", len(dirs))
	}
	if _, err := os.Stat(filepath.Join(root, "..", "escape")); !os.IsNotExist(err) {
		t.Fatal("a crafted channel value must never escape the output root")
	}
}

func TestPruneStaleKeepsOnlyCurrentFolders(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{"best/best_50.txt", "temporary/x.txt", "clean_ip/clean_configs.txt", "old_layout/a.txt", "best.next/b.txt", ".gitkeep"} {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	removed, err := PruneStale(root, []string{"best", "temporary"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(removed, ",") != "best.next,clean_ip,old_layout" {
		t.Fatalf("removed %v", removed)
	}
	for _, keep := range []string{"best/best_50.txt", "temporary/x.txt", ".gitkeep"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(keep))); err != nil {
			t.Fatalf("%s must be kept", keep)
		}
	}
	if removed, err := PruneStale(filepath.Join(root, "missing"), nil); err != nil || removed != nil {
		t.Fatal("a missing output dir is not an error")
	}
}
