package quality

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/clientfmt"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// fakeMihomo writes an executable stand-in for the mihomo binary. It
// records its arguments in args.txt next to itself and rejects any
// profile whose content contains BAD, like the real binary rejecting a
// malformed proxy. With alwaysFail it rejects everything, simulating a
// broken binary.
func fakeMihomo(t *testing.T, alwaysFail bool) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "mihomo")
	script := "#!/bin/sh\n" +
		"echo \"$@\" >> " + filepath.Join(dir, "args.txt") + "\n"
	if alwaysFail {
		script += "exit 1\n"
	} else {
		script += "grep -q BAD \"$3\" && exit 1\nexit 0\n"
	}
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func clashSettings(binary string) domain.QualitySettings {
	var settings domain.QualitySettings
	settings.ClientFormats.ClashPath = binary
	// Keep the sing-box lookup away from any binary on this machine.
	settings.Tester.SingBoxPath = filepath.Join(os.TempDir(), "no-such-sing-box")
	return settings
}

func TestClashValidationDropsRejectedConfig(t *testing.T) {
	binary := fakeMihomo(t, false)
	validators := findValidators(clashSettings(binary))
	if validators.clash == nil {
		t.Fatal("working mihomo binary was not accepted as validator")
	}
	render := func(proxies []clientfmt.Proxy) ([]byte, int) {
		var b strings.Builder
		for _, p := range proxies {
			b.WriteString(p.Name + "\n")
		}
		return []byte(b.String()), len(proxies)
	}
	proxies := []clientfmt.Proxy{{Name: "good-1"}, {Name: "BAD"}, {Name: "good-2"}}
	content, count, dropped := validatedProfile(proxies, render, validators.clash)
	if count != 2 || dropped != 1 {
		t.Fatalf("count=%d dropped=%d, want 2 and 1", count, dropped)
	}
	if strings.Contains(string(content), "BAD") {
		t.Fatalf("rejected config survived validation:\n%s", content)
	}
	args, err := os.ReadFile(filepath.Join(filepath.Dir(binary), "args.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(args)), "\n") {
		if !strings.HasPrefix(line, "-t -f ") || !strings.Contains(line, " -d ") {
			t.Fatalf("mihomo invoked without -t -f <file> -d <dir>: %q", line)
		}
	}
}

// A binary that rejects even the known-good probe profile must not be
// trusted: bisection against it would drop every config and publish
// empty profiles.
func TestBrokenMihomoIsNotTrusted(t *testing.T) {
	binary := fakeMihomo(t, true)
	validators := findValidators(clashSettings(binary))
	if validators.clash != nil {
		t.Fatal("broken mihomo binary was accepted as validator")
	}
}

func TestFindClashBinaryEnvAndMissing(t *testing.T) {
	binary := fakeMihomo(t, false)
	t.Setenv("MIHOMO_PATH", binary)
	if got := findClashBinary(""); got != binary {
		t.Fatalf("findClashBinary via MIHOMO_PATH = %q, want %q", got, binary)
	}
	t.Setenv("MIHOMO_PATH", filepath.Join(t.TempDir(), "missing"))
	t.Setenv("CLASH_PATH", "")
	if got := findClashBinary(filepath.Join(t.TempDir(), "also-missing")); got != "" {
		// A real mihomo/clash on PATH is a legitimate find; only fail
		// when the returned path is one of the missing ones.
		if strings.Contains(got, "missing") {
			t.Fatalf("findClashBinary returned missing path %q", got)
		}
	}
}
