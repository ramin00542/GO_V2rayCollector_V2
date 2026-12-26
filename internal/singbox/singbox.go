// Package singbox runs real connectivity probes through a short-lived
// sing-box process. The collector uses it for the QUIC based protocols
// (Hysteria2, TUIC) that Xray-core and the built-in Go dialers cannot run.
package singbox

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/clientfmt"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/xray"
)

// Supported reports whether the runner tests the protocol.
func Supported(protocol domain.Protocol) bool {
	return protocol == domain.ProtocolHysteria2 || protocol == domain.ProtocolTUIC
}

// FindBinary returns the sing-box binary to use: the configured path, the
// SING_BOX_PATH environment variable, or "sing-box" on PATH. It returns ""
// when none is executable.
func FindBinary(configured string) string {
	for _, candidate := range []string{configured, os.Getenv("SING_BOX_PATH")} {
		if candidate == "" {
			continue
		}
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate
		}
	}
	if path, err := exec.LookPath("sing-box"); err == nil {
		return path
	}
	return ""
}

// ClientConfig builds a sing-box config with a local mixed (SOCKS + HTTP)
// inbound on port routed to the link's outbound.
func ClientConfig(info linkinfo.Info, port int) ([]byte, error) {
	if !Supported(info.Protocol) {
		return nil, &xray.UnsupportedError{Reason: "sing-box runner only tests hysteria2 and tuic, not " + string(info.Protocol)}
	}
	outbound, ok := clientfmt.SingBoxOutbound(clientfmt.Proxy{Name: "proxy", Info: info})
	if !ok {
		return nil, &xray.UnsupportedError{Reason: "sing-box cannot express this " + string(info.Protocol) + " link"}
	}
	config := map[string]any{
		"log": map[string]any{"disabled": true},
		"inbounds": []any{map[string]any{
			"type": "mixed", "tag": "mixed-in", "listen": "127.0.0.1", "listen_port": port,
		}},
		"outbounds": []any{outbound},
		"route":     map[string]any{"final": "proxy"},
	}
	return json.MarshalIndent(config, "", "  ")
}

// Runner launches one sing-box process per probe.
type Runner struct {
	Binary         string
	ProbeURLs      []string
	Timeout        time.Duration
	WorkDir        string
	StartupTimeout time.Duration
}

// ProbeTunnel probes the link through sing-box and, on success, calls fn
// with a client that still goes through the tunnel. Links sing-box cannot
// express return *xray.UnsupportedError.
func (r *Runner) ProbeTunnel(ctx context.Context, info linkinfo.Info, fn xray.TunnelFunc) (time.Duration, error) {
	port, err := xray.FreePort()
	if err != nil {
		return 0, err
	}
	config, err := ClientConfig(info, port)
	if err != nil {
		return 0, err
	}
	process := &xray.Process{
		Name: "sing-box", Binary: r.Binary, Args: []string{"run", "-c"},
		ProbeURLs: r.ProbeURLs, Timeout: r.Timeout, WorkDir: r.WorkDir, StartupTimeout: r.StartupTimeout,
	}
	return process.ProbeTunnel(ctx, config, port, fn)
}
