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
// real client accepted it. The timeout bounds this one check.
type profileChecker func(content []byte, timeout time.Duration) error

// profileValidationBudget bounds all profile validation in one
// WriteOutputs call. Bisection over five profiles in two formats used
// to run one subprocess per node with only a per-check 30s cap, so a
// bad batch could spend many minutes here — after the network budget,
// before the quality state was saved.
const profileValidationBudget = 150 * time.Second

// profileCheckTimeout caps a single validator subprocess.
const profileCheckTimeout = 30 * time.Second

// profileValidators holds the checkers for both client formats. A nil
// checker means that format is published without binary validation.
type profileValidators struct {
	clash   profileChecker
	singbox profileChecker
}

// Minimal known-good profiles used to probe a validator binary before
// trusting it. A binary that rejects even these is broken (wrong
// architecture, missing shared libraries, a truncated download), and
// bisection against it would drop every config and publish empty
// profiles; such a checker is discarded and the profile is published
// unvalidated instead, with the quality report saying validation did
// not run.
var (
	clashProbeProfile   = []byte("mixed-port: 7890\nproxies: []\nproxy-groups: []\nrules:\n  - MATCH,DIRECT\n")
	singboxProbeProfile = []byte(`{"outbounds":[{"type":"direct","tag":"direct"}]}` + "\n")
)

// probeChecker returns check when it accepts the known-good probe
// profile, and nil when it does not.
func probeChecker(check profileChecker, probe []byte) profileChecker {
	if check == nil || check(probe, profileCheckTimeout) != nil {
		return nil
	}
	return check
}

// findValidators locates the mihomo/clash and sing-box binaries from the
// settings, environment, or PATH. The Collect workflow installs both
// (sing-box also serves the QUIC tests), so both profile formats are
// validated there; elsewhere each is validated wherever its binary is
// installed and passes the probe.
func findValidators(settings domain.QualitySettings) profileValidators {
	var v profileValidators
	if binary := findClashBinary(settings.ClientFormats.ClashPath); binary != "" {
		v.clash = probeChecker(func(content []byte, timeout time.Duration) error {
			return runProfileCheck(binary, "profile.yaml", content, timeout,
				func(path, dir string) []string { return []string{"-t", "-f", path, "-d", dir} })
		}, clashProbeProfile)
	}
	if binary := singbox.FindBinary(settings.Tester.SingBoxPath); binary != "" {
		v.singbox = probeChecker(func(content []byte, timeout time.Duration) error {
			return runProfileCheck(binary, "profile.json", content, timeout,
				func(path, dir string) []string { return []string{"check", "-c", path} })
		}, singboxProbeProfile)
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
func runProfileCheck(binary, name string, content []byte, timeout time.Duration, args func(path, dir string) []string) error {
	dir, err := os.MkdirTemp("", "v2c-validate-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0600); err != nil {
		return err
	}
	if timeout <= 0 || timeout > profileCheckTimeout {
		timeout = profileCheckTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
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
	content, count, dropped, _ := validatedSelection(proxies, render, check, time.Time{})
	return content, count, dropped
}

// validatedSelection is validatedProfile with a shared validation
// deadline (zero means only the per-check cap) and the kept proxies, so
// callers can backfill the slots validation emptied. When the deadline
// is already spent before the first check, the profile is published as
// rendered — the same best-effort fallback as having no binary —
// instead of dropping everything or running unbounded subprocesses.
func validatedSelection(proxies []clientfmt.Proxy, render func([]clientfmt.Proxy) ([]byte, int), check profileChecker, deadline time.Time) ([]byte, int, int, []clientfmt.Proxy) {
	if check == nil || len(proxies) == 0 {
		content, count := render(proxies)
		return content, count, 0, proxies
	}
	if !deadline.IsZero() && time.Until(deadline) <= 0 {
		content, count := render(proxies)
		return content, count, 0, proxies
	}
	kept := filterValid(proxies, render, check, deadline)
	content, count := render(kept)
	return content, count, len(proxies) - len(kept), kept
}

// filterValid returns the subset of proxies whose rendered profile the
// checker accepts, found by bisection: a failing set is split in half
// until the single offending configs are isolated and dropped. The
// whole set is checked first, so a clean profile costs one validation.
// A branch that cannot be checked before the deadline is dropped
// rather than published unproven inside a profile already known to
// fail.
func filterValid(proxies []clientfmt.Proxy, render func([]clientfmt.Proxy) ([]byte, int), check profileChecker, deadline time.Time) []clientfmt.Proxy {
	if len(proxies) == 0 {
		return proxies
	}
	timeout := profileCheckTimeout
	if !deadline.IsZero() {
		timeout = time.Until(deadline)
		if timeout <= 0 {
			return nil
		}
		if timeout > profileCheckTimeout {
			timeout = profileCheckTimeout
		}
	}
	content, _ := render(proxies)
	if check(content, timeout) == nil {
		return proxies
	}
	if len(proxies) == 1 {
		return nil
	}
	mid := len(proxies) / 2
	kept := filterValid(proxies[:mid], render, check, deadline)
	kept = append(kept, filterValid(proxies[mid:], render, check, deadline)...)
	return kept
}

// profilePool is the ordered candidate list for one client profile: the
// published top list first, then the rest of the eligible pool, so
// configs the format cannot express (or the validator drops) are
// backfilled from the same tier instead of shrinking the profile —
// the Iran Clash/sing-box profiles used to publish ~155 of 200 while
// hundreds of eligible configs waited unused.
func profilePool(top, rest []Ranked, cap int) []Ranked {
	seen := make(map[string]bool, len(top))
	out := make([]Ranked, 0, len(top))
	for _, item := range top {
		if !seen[item.Key] {
			seen[item.Key] = true
			out = append(out, item)
		}
	}
	for _, item := range rest {
		if cap > 0 && len(out) >= cap {
			break
		}
		if !seen[item.Key] {
			seen[item.Key] = true
			out = append(out, item)
		}
	}
	return out
}

// buildProfile fills one client profile to limit proxies from the
// ordered pool: unconvertible configs are skipped, validator drops are
// backfilled from the pool in bounded rounds, and validation shares
// the caller's deadline. It returns the rendered profile, how many
// proxies it contains, and how many pool candidates were rejected
// (unconvertible or dropped by the validator) while filling it.
func buildProfile(pool []Ranked, limit int, toProxy func(Ranked) clientfmt.Proxy, convertible func(clientfmt.Proxy) bool, render func([]clientfmt.Proxy) ([]byte, int), check profileChecker, deadline time.Time) ([]byte, int, int) {
	if limit <= 0 {
		content, count := render(nil)
		return content, count, 0
	}
	rejected := 0
	next := 0
	take := func(n int) []clientfmt.Proxy {
		var out []clientfmt.Proxy
		for next < len(pool) && len(out) < n {
			proxy := toProxy(pool[next])
			next++
			if !convertible(proxy) {
				rejected++
				continue
			}
			out = append(out, proxy)
		}
		return out
	}
	selected := take(limit)
	content, count, dropped, kept := validatedSelection(selected, render, check, deadline)
	rejected += dropped
	// Backfill validator drops from the pool. Each round revalidates
	// the whole profile; three rounds bound the subprocess cost while
	// covering the drop rates seen in production.
	for round := 0; round < 3 && count < limit && next < len(pool); round++ {
		extra := take(limit - count)
		if len(extra) == 0 {
			break
		}
		selected = append(append([]clientfmt.Proxy{}, kept...), extra...)
		content, count, dropped, kept = validatedSelection(selected, render, check, deadline)
		rejected += dropped
	}
	return content, count, rejected
}
