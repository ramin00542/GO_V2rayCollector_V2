package quality

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// ExitInfo is what an exit IP lookup through a tunnel returns.
type ExitInfo struct {
	IP  string
	Loc string // ISO country from a Cloudflare trace, when available
}

// ExitDetector reads the public exit address of a tunnel. URLs are tried in
// order; a Cloudflare /cdn-cgi/trace body ("ip=...\nloc=...") and a plain
// address body (api.ipify.org) are both understood.
type ExitDetector struct {
	URLs    []string
	Timeout time.Duration
}

// Detect fetches the exit IP through the client.
func (d *ExitDetector) Detect(ctx context.Context, client *http.Client) (ExitInfo, error) {
	if d == nil || len(d.URLs) == 0 {
		return ExitInfo{}, errors.New("no exit IP URL configured")
	}
	timeout := d.Timeout
	if timeout <= 0 {
		timeout = 6 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var lastErr error
	for _, target := range d.URLs {
		if ctx.Err() != nil {
			break
		}
		info, err := fetchExit(ctx, client, target)
		if err == nil {
			return info, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = ctx.Err()
	}
	return ExitInfo{}, lastErr
}

func fetchExit(ctx context.Context, client *http.Client, target string) (ExitInfo, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return ExitInfo{}, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 GO_V2rayCollector exit-ip")
	response, err := client.Do(request)
	if err != nil {
		return ExitInfo{}, err
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 16<<10))
	if response.StatusCode != http.StatusOK {
		return ExitInfo{}, fmt.Errorf("exit IP %s returned HTTP %d", target, response.StatusCode)
	}
	info := ParseExitBody(string(body))
	if info.IP == "" {
		return ExitInfo{}, fmt.Errorf("exit IP %s: no address in response", target)
	}
	return info, nil
}

// ParseExitBody understands a Cloudflare trace or a bare IP address.
func ParseExitBody(body string) ExitInfo {
	trace := ParseTrace(body)
	if ip := net.ParseIP(trace["ip"]); ip != nil && isPublic(ip) {
		return ExitInfo{IP: ip.String(), Loc: normalizeCountry(trace["loc"])}
	}
	if ip := net.ParseIP(strings.TrimSpace(body)); ip != nil && isPublic(ip) {
		return ExitInfo{IP: ip.String()}
	}
	return ExitInfo{}
}

// ParseTrace parses key=value lines of a Cloudflare /cdn-cgi/trace body.
func ParseTrace(body string) map[string]string {
	out := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(body))
	for scanner.Scan() {
		key, value, ok := strings.Cut(strings.TrimSpace(scanner.Text()), "=")
		if ok && key != "" {
			out[key] = strings.TrimSpace(value)
		}
	}
	return out
}

func normalizeCountry(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	if len(value) != 2 || value == "XX" || value == "T1" {
		return ""
	}
	for _, r := range value {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return value
}
