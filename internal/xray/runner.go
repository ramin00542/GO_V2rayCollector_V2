package xray

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
)

// Runner launches one xray process per probe.
type Runner struct {
	Binary    string
	ProbeURLs []string
	Timeout   time.Duration
	WorkDir   string
	// StartupTimeout bounds how long we wait for the SOCKS inbound to listen.
	StartupTimeout time.Duration
}

// FindBinary returns the xray binary to use: the configured path, the
// XRAY_PATH environment variable, or "xray" on PATH. It returns "" when none
// is executable.
func FindBinary(configured string) string {
	for _, candidate := range []string{configured, os.Getenv("XRAY_PATH")} {
		if candidate == "" {
			continue
		}
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode()&0111 != 0 {
			return candidate
		}
	}
	if path, err := exec.LookPath("xray"); err == nil {
		return path
	}
	return ""
}

// TunnelFunc runs extra requests through a tunnel that just passed its
// connectivity probe (exit IP detection, AI-readiness checks). The client
// does not follow redirects.
type TunnelFunc func(ctx context.Context, client *http.Client)

// TunnelClient wraps a tunnel transport for a TunnelFunc.
func TunnelClient(transport http.RoundTripper, timeout time.Duration) *http.Client {
	return &http.Client{Transport: transport, Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// Probe runs xray for the link and measures a request through it.
func (r *Runner) Probe(ctx context.Context, info linkinfo.Info) (time.Duration, error) {
	return r.ProbeTunnel(ctx, info, nil)
}

// ProbeTunnel is Probe that, after a successful probe, calls fn with a client
// that still goes through the running xray process.
func (r *Runner) ProbeTunnel(ctx context.Context, info linkinfo.Info, fn TunnelFunc) (time.Duration, error) {
	port, err := FreePort()
	if err != nil {
		return 0, err
	}
	config, err := ClientConfig(info, port)
	if err != nil {
		return 0, err
	}
	process := &Process{
		Name: "xray", Binary: r.Binary, Args: []string{"run", "-c"},
		ProbeURLs: r.ProbeURLs, Timeout: r.Timeout, WorkDir: r.WorkDir, StartupTimeout: r.StartupTimeout,
	}
	return process.ProbeTunnel(ctx, config, port, fn)
}

// Process runs one proxy client binary (xray, sing-box) per probe: it writes
// the JSON config to a temporary file, starts "<Binary> <Args...> <file>",
// waits for the local SOCKS/mixed inbound on port, probes through it and
// always kills the process and removes the file.
type Process struct {
	Name      string // used in error messages and temp file names
	Binary    string
	Args      []string // the config path is appended
	ProbeURLs []string
	Timeout   time.Duration
	WorkDir   string
	// StartupTimeout bounds how long we wait for the inbound to listen.
	StartupTimeout time.Duration
}

// ProbeTunnel runs the process with config and probes through 127.0.0.1:port.
// fn, when not nil, runs only after a successful probe.
func (p *Process) ProbeTunnel(ctx context.Context, config []byte, port int, fn TunnelFunc) (time.Duration, error) {
	name := p.Name
	if name == "" {
		name = "proxy"
	}
	file, err := os.CreateTemp(p.WorkDir, name+"-*.json")
	if err != nil {
		return 0, fmt.Errorf("create %s config: %w", name, err)
	}
	path := file.Name()
	defer os.Remove(path)
	if _, err := file.Write(config); err != nil {
		file.Close()
		return 0, err
	}
	if err := file.Close(); err != nil {
		return 0, err
	}

	args := append(append([]string(nil), p.Args...), path)
	cmd := exec.Command(p.Binary, args...)
	cmd.Dir = filepath.Dir(path)
	cmd.Stdout = io.Discard
	// Keep the first 1 KiB of stderr so an early exit can report why
	// (invalid config, a build without QUIC support, ...). A probe runs
	// one process, so the buffer stays small.
	stderr := &limitedBuffer{max: 1024}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start %s: %w", name, err)
	}
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	defer func() {
		_ = cmd.Process.Kill()
		<-exited
	}()

	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	startup := p.StartupTimeout
	if startup <= 0 {
		startup = 3 * time.Second
	}
	if err := waitListening(ctx, name, address, startup, exited, stderr.text); err != nil {
		return 0, err
	}
	proxyURL := &url.URL{Scheme: "socks5", Host: address}
	transport := &http.Transport{Proxy: http.ProxyURL(proxyURL), DisableKeepAlives: true, TLSHandshakeTimeout: p.Timeout}
	defer transport.CloseIdleConnections()
	latency, err := HTTPProbe(ctx, transport, p.ProbeURLs, p.Timeout)
	if err == nil && fn != nil {
		fn(ctx, TunnelClient(transport, p.Timeout))
	}
	return latency, err
}

// HTTPProbe fetches the probe URLs in order through the transport and
// returns the latency of the first successful (2xx/3xx) response. The
// timeout covers all URLs together so a dead proxy costs one timeout, not
// one per URL.
func HTTPProbe(ctx context.Context, transport http.RoundTripper, urls []string, timeout time.Duration) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	client := &http.Client{Transport: transport, Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var lastErr error = errors.New("no probe URL configured")
	for _, target := range urls {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			lastErr = err
			continue
		}
		request.Header.Set("User-Agent", "Mozilla/5.0 GO_V2rayCollector probe")
		started := time.Now()
		response, err := client.Do(request)
		if err != nil {
			lastErr = err
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
		response.Body.Close()
		latency := time.Since(started)
		if response.StatusCode >= 200 && response.StatusCode < 400 {
			if latency < time.Millisecond {
				latency = time.Millisecond
			}
			return latency, nil
		}
		lastErr = fmt.Errorf("probe %s returned HTTP %d", target, response.StatusCode)
	}
	return 0, lastErr
}

// limitedBuffer stores the first max bytes written to it and discards the
// rest. It never fails, so it is safe as a process stderr sink.
type limitedBuffer struct {
	buf []byte
	max int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if room := b.max - len(b.buf); room > 0 {
		if len(p) > room {
			p = p[:room]
		}
		b.buf = append(b.buf, p...)
	}
	return n, nil
}

// text returns the captured output as a single trimmed line, without the
// ANSI colour codes tools such as sing-box and xray print.
func (b *limitedBuffer) text() string {
	s := ansiPattern.ReplaceAllString(string(b.buf), "")
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

func waitListening(ctx context.Context, name, address string, limit time.Duration, exited <-chan struct{}, detail func() string) error {
	deadline := time.Now().Add(limit)
	for {
		conn, err := net.DialTimeout("tcp", address, 200*time.Millisecond)
		if err == nil {
			conn.Close()
			return nil
		}
		select {
		case <-exited:
			if detail != nil {
				if msg := detail(); msg != "" {
					return fmt.Errorf("%s exited before listening: %s", name, msg)
				}
			}
			return fmt.Errorf("%s exited before listening (invalid config?)", name)
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s did not start listening in time", name)
		}
	}
}

// FreePort asks the kernel for an unused local TCP port.
func FreePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}
