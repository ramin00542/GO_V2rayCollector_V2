package output

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

type SnapshotOptions struct {
	KeepUnknown     bool
	WritePerChannel bool
	WriteProtocols  bool
	WriteCombined   bool
	// PublishHTTPProxies writes http.txt/https.txt. When false (the
	// default) http(s) proxies are held: no file for any tier, channel or
	// source gets them.
	PublishHTTPProxies bool
}

// IsHTTPProtocol reports whether a protocol is a generic http(s) proxy.
func IsHTTPProtocol(protocol domain.Protocol) bool {
	return protocol == domain.ProtocolHTTP || protocol == domain.ProtocolHTTPS
}

// HeldHTTPProxies counts the http(s) proxies among entries, the ones that
// are kept in state but not published while PublishHTTPProxies is off.
func HeldHTTPProxies(entries []state.Entry) int {
	count := 0
	for _, entry := range entries {
		if IsHTTPProtocol(entry.Protocol) && domain.IsHTTPProxyURL(entry.Value) {
			count++
		}
	}
	return count
}

// renamePath is os.Rename; tests replace it to simulate a failing swap.
var renamePath = os.Rename

// Publish writes the snapshot into a sibling directory and swaps it into
// place. The previous snapshot is moved aside (not deleted) before the new
// one is activated and is restored if activation fails, so an interrupted
// publish never leaves the output directory missing or half-written.
func Publish(root string, entries []state.Entry, start, end time.Time, options SnapshotOptions) error {
	next := root + ".next"
	old := root + ".prev"
	if err := os.RemoveAll(next); err != nil {
		return err
	}
	if err := writeSnapshot(next, entries, start, end, options); err != nil {
		os.RemoveAll(next)
		return err
	}

	// Move the current snapshot aside. Removing it first (the old behaviour)
	// left a window where neither the old nor the new tree existed.
	hadOld := false
	if _, err := os.Stat(root); err == nil {
		_ = os.RemoveAll(old)
		if err := renamePath(root, old); err != nil {
			os.RemoveAll(next)
			return fmt.Errorf("move previous snapshot aside: %w", err)
		}
		hadOld = true
	} else if !os.IsNotExist(err) {
		os.RemoveAll(next)
		return err
	}

	if err := renamePath(next, root); err != nil {
		if hadOld {
			_ = renamePath(old, root)
		}
		os.RemoveAll(next)
		return fmt.Errorf("activate new snapshot: %w", err)
	}
	if hadOld {
		_ = os.RemoveAll(old)
	}
	return nil
}

func writeSnapshot(root string, entries []state.Entry, start, end time.Time, options SnapshotOptions) error {
	if err := os.MkdirAll(root, 0755); err != nil {
		return fmt.Errorf("create snapshot root: %w", err)
	}
	files := make(map[string]map[string]bool)
	for _, entry := range entries {
		if entry.Protocol == domain.ProtocolUnknown && !options.KeepUnknown {
			continue
		}
		if IsHTTPProtocol(entry.Protocol) && (!options.PublishHTTPProxies || !domain.IsHTTPProxyURL(entry.Value)) {
			continue
		}
		if domain.IsNonConfigValue(entry.Value) {
			continue
		}
		info, ok := domain.ProtocolInfoFor(entry.Protocol)
		if !ok {
			continue
		}
		for _, observation := range entry.Observations {
			if observation.LastSeenAt.Before(start) || !observation.LastSeenAt.Before(end) {
				continue
			}
			sourceDir := "subscription"
			if observation.Kind == domain.SourceTelegram {
				sourceDir = "telegram"
			}
			if options.WriteProtocols {
				directory := filepath.Join(root, sourceDir, "protocols")
				if info.TelegramProxy {
					directory = filepath.Join(root, sourceDir, "telegram-proxies")
				}
				add(files, filepath.Join(directory, info.FileName), entry.Value)
				if options.WritePerChannel && observation.Kind == domain.SourceTelegram {
					// Only plain channel names become folders: older state
					// stored whole URLs ("https://t.me/s/x"), which must never
					// turn into nested or escaping paths.
					if name := domain.NormalizeChannelName(observation.Channel); name != "" {
						add(files, filepath.Join(root, "telegram", "channels", name, info.FileName), entry.Value)
					}
				}
			}
			// Combined all files are intended for VPN client subscriptions.
			// Generic HTTP/SOCKS and Telegram-native proxies remain available in
			// their dedicated protocol/proxy outputs, but never enter *_all.txt.
			if options.WriteCombined && isVPNProtocol(entry.Protocol) {
				add(files, filepath.Join(root, sourceDir+"_all.txt"), entry.Value)
			}
		}
	}
	for filename, values := range files {
		if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
		items := make([]string, 0, len(values))
		for value := range values {
			items = append(items, value)
		}
		sort.Strings(items)
		// Global de-duplication: renamed copies of one config (same server,
		// credential and transport) are listed once.
		items = linkinfo.UniqueLinks(items)
		if err := os.WriteFile(filename, []byte(strings.Join(items, "\n")+"\n"), 0644); err != nil {
			return fmt.Errorf("write output %s: %w", filename, err)
		}
	}
	return nil
}

func isVPNProtocol(protocol domain.Protocol) bool {
	// VPN protocols are those that provide full VPN functionality
	// and are suitable for inclusion in combined subscription files.
	// Telegram-native proxies (MTProto, TelegramSOCKS) and generic HTTP/SOCKS
	// proxies are NOT considered VPN protocols and should not enter *_all.txt files.
	switch protocol {
	case domain.ProtocolVMess,
		domain.ProtocolVLESS,
		domain.ProtocolTrojan,
		domain.ProtocolShadowsocks,
		domain.ProtocolShadowsocksR,
		domain.ProtocolHysteria,
		domain.ProtocolHysteria2,
		domain.ProtocolTUIC,
		domain.ProtocolWireGuard,
		domain.ProtocolWARP,
		domain.ProtocolNaiveProxy,
		domain.ProtocolBrook,
		domain.ProtocolArgo,
		domain.ProtocolSlipnet,
		domain.ProtocolInvizible:
		return true
	default:
		return false
	}
}

func add(files map[string]map[string]bool, filename, value string) {
	if files[filename] == nil {
		files[filename] = make(map[string]bool)
	}
	files[filename][value] = true
}

func DayBounds(day time.Time) (time.Time, time.Time) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(0, 0, 1)
}
