package purge

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/health"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

// Fake hosts and tokens only.
const (
	fakeToken = "FAKEtoken0123456789abcdefFAKE"
	panelURL  = "https://panel.example.com:2096/sub/" + fakeToken
	webURL    = "https://example.com:8443/page"
	bareURL   = "http://192.0.2.10:8080"
	proxyURL  = "http://user:pass@192.0.2.11:8080"
	vlessURL  = "vless://id@example.com:443?security=tls#ok"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestStatePurge(t *testing.T) {
	root := t.TempDir()
	stateDir := filepath.Join(root, "data", "state")
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	store, err := state.Open(filepath.Join(stateDir, "configs.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i, value := range []string{panelURL, webURL, bareURL, proxyURL, vlessURL, "https://t.me/proxy?server=192.0.2.12&port=443&secret=ab"} {
		protocol := domain.ProtocolHTTPS
		switch {
		case strings.HasPrefix(value, "vless"):
			protocol = domain.ProtocolVLESS
		case strings.Contains(value, "t.me/proxy"):
			protocol = domain.ProtocolMTProto
		case strings.HasPrefix(value, "http://"):
			protocol = domain.ProtocolHTTP
		}
		store.Upsert(domain.ParsedConfig{Value: value, Protocol: protocol, Fingerprint: string(rune('a' + i))}, domain.SourceTelegram, "chan", now)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	candidates, err := state.OpenCandidates(filepath.Join(stateDir, "candidates.json"))
	if err != nil {
		t.Fatal(err)
	}
	candidates.Observe(domain.DiscoverySource, panelURL, "telegram:chan", now)
	upstream := "https://raw.githubusercontent.com/someone/repo/main/sub.txt"
	candidates.Observe(domain.DiscoverySource, upstream, "telegram:chan", now)
	// An origin label as older versions wrote it: the full source URL.
	candidates.Observe(domain.DiscoverySource, upstream, "source:"+upstream, now)
	candidates.Observe(domain.DiscoveryChannel, "some_channel", "telegram:chan", now)
	if err := candidates.Save(); err != nil {
		t.Fatal(err)
	}

	q, err := quality.OpenStore(filepath.Join(stateDir, "quality.json"))
	if err != nil {
		t.Fatal(err)
	}
	q.Data.Records["a"] = &quality.Record{Value: vlessURL, Protocol: domain.ProtocolVLESS}
	q.Data.Records["b"] = &quality.Record{Value: "trojan://pw@example.com:443#" + panelURL, Protocol: domain.ProtocolTrojan}
	if err := q.Save(); err != nil {
		t.Fatal(err)
	}

	// health.json as an older version wrote it: the record is keyed by the raw
	// source URL and its error embeds that URL.
	legacyHealth, err := json.Marshal(map[string]interface{}{
		"channels": map[string]interface{}{},
		"sources": map[string]interface{}{
			panelURL: map[string]interface{}{
				"status": health.StatusNotFound, "last_checked_at": now,
				"consecutive_failures": 1, "last_error": "GET " + panelURL + ": HTTP 404",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(stateDir, "health.json"), string(legacyHealth))

	counts, err := State(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if counts.ConfigsDropped != 3 || counts.CandidatesDropped != 1 || counts.QualityDropped != 1 || counts.HealthRedacted != 1 || counts.OriginsHashed != 1 {
		t.Fatalf("unexpected counts %+v", counts)
	}
	for _, name := range []string{"configs.json", "candidates.json", "quality.json"} {
		content := read(t, filepath.Join(stateDir, name))
		if strings.Contains(content, fakeToken) || strings.Contains(content, "example.com:8443") || strings.Contains(content, "192.0.2.10") {
			t.Fatalf("%s still holds a non-config value", name)
		}
	}
	kept := read(t, filepath.Join(stateDir, "configs.json"))
	for _, want := range []string{"192.0.2.11", "vless://", "t.me/proxy"} {
		if !strings.Contains(kept, want) {
			t.Fatalf("configs.json lost a config (%s)", want)
		}
	}
	candidatesContent := read(t, filepath.Join(stateDir, "candidates.json"))
	if !strings.Contains(candidatesContent, "raw.githubusercontent.com") {
		t.Fatal("ordinary source candidates must stay")
	}
	var onDisk state.CandidateData
	if err := json.Unmarshal([]byte(candidatesContent), &onDisk); err != nil {
		t.Fatal(err)
	}
	wantOrigin := "source:" + domain.SourceID(upstream)
	foundHashed := false
	for _, candidate := range onDisk.Candidates {
		for origin := range candidate.Origins {
			if rest, ok := strings.CutPrefix(origin, "source:"); ok && strings.Contains(rest, "://") {
				t.Fatalf("candidates.json still has a raw URL origin label: %q", origin)
			}
			if origin == wantOrigin {
				foundHashed = true
			}
		}
	}
	if !foundHashed {
		t.Fatal("origin label was not rewritten to the source ID")
	}
	healthContent := read(t, filepath.Join(stateDir, "health.json"))
	if strings.Contains(healthContent, fakeToken) || strings.Contains(healthContent, "panel.example.com") {
		t.Fatal("health.json still holds the source URL")
	}
	if !strings.Contains(healthContent, `"`+domain.SourceID(panelURL)+`"`) {
		t.Fatal("health record is not keyed by the source ID")
	}
	if !strings.Contains(healthContent, domain.SourceID(panelURL)+": HTTP 404") {
		t.Fatal("health error not redacted to the source ID")
	}

	// Idempotent: a second run changes nothing.
	again, err := State(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if again != (Counts{}) {
		t.Fatalf("second purge changed state: %+v", again)
	}
}

func TestFilesPurge(t *testing.T) {
	root := t.TempDir()
	plain := filepath.Join(root, "output", "temporary", "telegram", "protocols", "https.txt")
	writeFile(t, plain, strings.Join([]string{panelURL, webURL, proxyURL}, "\n")+"\n")
	mixed := filepath.Join(root, "archive", "all", "telegram_all.txt")
	writeFile(t, mixed, vlessURL+"\n"+"trojan://pw@example.com:443#"+panelURL+"\n")

	for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawURLEncoding} {
		name := "std_base64.txt"
		if encoding == base64.RawURLEncoding {
			name = "rawurl_base64.txt"
		}
		path := filepath.Join(root, "output", "best", name)
		body := strings.Join([]string{vlessURL, panelURL, bareURL, proxyURL}, "\n")
		writeFile(t, path, encoding.EncodeToString([]byte(body))+"\n")
	}
	report := filepath.Join(root, "reports", "README.md")
	writeFile(t, report, "# Report\n\nfailed sources: `"+panelURL+"`\n\nsite: https://ramin00542.github.io/v2ray-configs/sub/best/best_200_base64.txt\n"+webURL+"\n")
	healthReport := filepath.Join(root, "data", "reports", "sources-health.md")
	writeFile(t, healthReport, "- `"+panelURL+"` (dead)\n- `src-0123456789` (dead)\n")
	index := filepath.Join(root, "output", "best", "top.json")
	top, _ := json.MarshalIndent(map[string]any{"top": []any{
		map[string]any{"link": vlessURL, "score": 1},
		map[string]any{"link": panelURL, "score": 2},
		map[string]any{"link": webURL, "score": 3},
	}, "probe": "https://www.gstatic.com/generate_204"}, "", "  ")
	writeFile(t, index, string(top)+"\n")
	untouched := filepath.Join(root, "output", "best", "best_10.txt")
	writeFile(t, untouched, vlessURL+"\n")

	counts, err := Files([]string{filepath.Join(root, "output"), filepath.Join(root, "archive"), filepath.Join(root, "reports"), filepath.Join(root, "data", "reports"), filepath.Join(root, "missing")})
	if err != nil {
		t.Fatal(err)
	}
	if counts.FilesChanged != 7 || counts.EntriesRemoved != 11 {
		t.Fatalf("unexpected counts %+v", counts)
	}

	if got := read(t, plain); got != proxyURL+"\n" {
		t.Fatalf("plain list: only the credential proxy must stay, got %d bytes", len(got))
	}
	if got := read(t, mixed); got != vlessURL+"\n" {
		t.Fatal("line carrying a token link not removed")
	}
	for name, encoding := range map[string]*base64.Encoding{"std_base64.txt": base64.StdEncoding, "rawurl_base64.txt": base64.RawURLEncoding} {
		content := read(t, filepath.Join(root, "output", "best", name))
		if !strings.HasSuffix(content, "\n") {
			t.Fatalf("%s lost its trailing newline", name)
		}
		decoded, err := encoding.DecodeString(strings.TrimSpace(content))
		if err != nil {
			t.Fatalf("%s not re-encoded in its own encoding: %v", name, err)
		}
		if string(decoded) != vlessURL+"\n"+proxyURL {
			t.Fatalf("%s: unexpected decoded content", name)
		}
	}
	readme := read(t, report)
	if strings.Contains(readme, fakeToken) || !strings.Contains(readme, "ramin00542.github.io") || !strings.Contains(readme, webURL) {
		t.Fatal("report: token line must go, own links and prose links stay")
	}
	if h := read(t, healthReport); strings.Contains(h, fakeToken) || !strings.Contains(h, "src-0123456789") {
		t.Fatal("health report not cleaned")
	}
	topJSON := read(t, index)
	if strings.Contains(topJSON, fakeToken) || strings.Contains(topJSON, "example.com:8443") || !strings.Contains(topJSON, "vless://") || !strings.Contains(topJSON, "gstatic.com") {
		t.Fatal("top.json not cleaned as expected")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(topJSON), &decoded); err != nil {
		t.Fatal("top.json no longer valid JSON:", err)
	}
	if got := read(t, untouched); got != vlessURL+"\n" {
		t.Fatal("clean file changed")
	}

	again, err := Files([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if again.FilesChanged != 0 {
		t.Fatalf("second purge changed files: %+v", again)
	}
}

func TestRunWithoutAnyFolders(t *testing.T) {
	counts, err := Run(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if counts != (Counts{}) {
		t.Fatalf("empty root: %+v", counts)
	}
}
