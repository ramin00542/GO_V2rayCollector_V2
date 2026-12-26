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
	"strconv"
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
	port, err := freePort()
	if err != nil {
		return 0, err
	}
	config, err := ClientConfig(info, port)
	if err != nil {
		return 0, err
	}
	file, err := os.CreateTemp(r.WorkDir, "xray-*.json")
	if err != nil {
		return 0, fmt.Errorf("create xray config: %w", err)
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

	cmd := exec.Command(r.Binary, "run", "-c", path)
	cmd.Dir = filepath.Dir(path)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("start xray: %w", err)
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
	startup := r.StartupTimeout
	if startup <= 0 {
		startup = 3 * time.Second
	}
	if err := waitListening(ctx, address, startup, exited); err != nil {
		return 0, err
	}
	proxyURL := &url.URL{Scheme: "socks5", Host: address}
	transport := &http.Transport{Proxy: http.ProxyURL(proxyURL), DisableKeepAlives: true, TLSHandshakeTimeout: r.Timeout}
	defer transport.CloseIdleConnections()
	latency, err := HTTPProbe(ctx, transport, r.ProbeURLs, r.Timeout)
	if err == nil && fn != nil {
		fn(ctx, TunnelClient(transport, r.Timeout))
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

func waitListening(ctx context.Context, address string, limit time.Duration, exited <-chan struct{}) error {
	deadline := time.Now().Add(limit)
	for {
		conn, err := net.DialTimeout("tcp", address, 200*time.Millisecond)
		if err == nil {
			conn.Close()
			return nil
		}
		select {
		case <-exited:
			return errors.New("xray exited before listening (invalid config?)")
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			return errors.New("xray did not start listening in time")
		}
	}
}

func freePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}
