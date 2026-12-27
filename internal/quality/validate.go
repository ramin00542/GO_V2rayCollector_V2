package quality

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/clientfmt"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/singbox"
)

// Profile validation runs the rendered Clash (mihomo) and sing-box
// profiles through the real client binaries before publishing, so one
// malformed config cannot break the whole subscription in every user's
// client. When a profile fails, the offending configs are found by
// bisection and dropped, and the profile is re-rendered without them.
//
// Validation is best-effort by design: when no binary is available (a
// local run without mihomo/sing-box installed) the profile is published
// as rendered, exactly as before. A missing or failing validator must
// never fail the collect run or block the other outputs.

// profileChecker validates one rendered profile; a nil error means the
// real client accepted it.
type profileChecker func(content []byte) error

// profileValidators holds the checkers for both client formats. A nil
// checker means that format is published without binary validation.
type profileValidators struct {
	clash   profileChecker
	singbox profileChecker
}

// findValidators locates the mihomo/clash and sing-box binaries from the
// settings, environment, or PATH. GitHub Actions runs install sing-box
// for the QUIC tests, so that profile is validated there; mihomo is
// validated wherever it is installed.
func findValidators(settings domain.QualitySettings) profileValidators {
	var v profileValidators
	if binary := findClashBinary(settings.ClientFormats.ClashPath); binary != "" {
		v.clash = func(content []byte) error {
			return runProfileCheck(binary, "profile.yaml", content,
				func(path, dir string) []string { return []string{"-t", "-f", path, "-d", dir} })
		}
	}
	if binary := singbox.FindBinary(settings.Tester.SingBoxPath); binary != "" {
		v.singbox = func(content []byte) error {
			return runProfileCheck(binary, "profile.json", content,
				func(path, dir string) []string { return []string{"check", "-c", path} })
		}
	}
	return v
}

// findClashBinary returns the mihomo/clash binary to validate with: the
// configured path, $MIHOMO_PATH / $CLASH_PATH, or mihomo/clash-meta/clash
// on PATH. It returns "" when none is executable.
func findClashBinary(configured string) string {
	for _, candidate := range []string{configured, os.Getenv("MIHOMO_PATH"), os.Getenv("CLASH_PATH")} {
		if candidate == "" {
			continue
		}
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate
		}
	}
	for _, name := range []string{"mihomo", "clash-meta", "clash"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// runProfileCheck writes the profile to a temp file and asks the real
// client binary to validate it, with a bounded runtime.
func runProfileCheck(binary, name string, content []byte, args func(path, dir string) []string) error {
	dir, err := os.MkdirTemp("", "v2c-validate-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0600); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args(path, dir)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s rejected the profile: %v: %s", filepath.Base(binary), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// validatedProfile renders proxies with render and, when check is
// available, keeps only the proxies the real client accepts. It returns
// the rendered profile, how many proxies it contains, and how many were
// dropped for breaking validation. With no checker the profile is
// rendered as-is.
func validatedProfile(proxies []clientfmt.Proxy, render func([]clientfmt.Proxy) ([]byte, int), check profileChecker) ([]byte, int, int) {
	if check == nil || len(proxies) == 0 {
		content, count := render(proxies)
		return content, count, 0
	}
	kept := filterValid(proxies, render, check)
	content, count := render(kept)
	return content, count, len(proxies) - len(kept)
}

// filterValid returns the subset of proxies whose rendered profile the
// checker accepts, found by bisection: a failing set is split in half
// until the single offending configs are isolated and dropped. The
// whole set is checked first, so a clean profile costs one validation.
func filterValid(proxies []clientfmt.Proxy, render func([]clientfmt.Proxy) ([]byte, int), check profileChecker) []clientfmt.Proxy {
	if len(proxies) == 0 {
		return proxies
	}
	content, _ := render(proxies)
	if check(content) == nil {
		return proxies
	}
	if len(proxies) == 1 {
		return nil
	}
	mid := len(proxies) / 2
	kept := filterValid(proxies[:mid], render, check)
	kept = append(kept, filterValid(proxies[mid:], render, check)...)
	return kept
}
