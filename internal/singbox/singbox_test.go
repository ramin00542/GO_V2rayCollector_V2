package singbox

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/linkinfo"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/testutil"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/xray"
)

// TestMain lets the test binary act as a fake sing-box: with
// FAKE_SING_BOX_MODE=socks it reads the generated config and serves SOCKS5 on
// the mixed inbound port.
func TestMain(m *testing.M) {
	switch os.Getenv("FAKE_SING_BOX_MODE") {
	case "":
		os.Exit(m.Run())
	case "crash":
		os.Exit(1)
	case "socks":
		fakeSingBox()
	}
}

func fakeSingBox() {
	path := os.Args[len(os.Args)-1]
	content, err := os.ReadFile(path)
	if err != nil {
		os.Exit(2)
	}
	var config struct {
		Inbounds []struct {
			Type       string `json:"type"`
			ListenPort int    `json:"listen_port"`
		} `json:"inbounds"`
		Outbounds []map[string]any `json:"outbounds"`
	}
	if json.Unmarshal(content, &config) != nil || len(config.Inbounds) != 1 || config.Inbounds[0].Type != "mixed" || len(config.Outbounds) != 1 {
		os.Exit(3)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(config.Inbounds[0].ListenPort))
	if err != nil {
		os.Exit(4)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			os.Exit(0)
		}
		go testutil.ServeSOCKS5(conn)
	}
}

func mustInfo(t *testing.T, link string) linkinfo.Info {
	t.Helper()
	info, err := linkinfo.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestClientConfig(t *testing.T) {
	info := mustInfo(t, "hysteria2://secret@example.com:8443?obfs=salamander&obfs-password=ob&sni=sni.example&insecure=1")
	content, err := ClientConfig(info, 2080)
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	if err := json.Unmarshal(content, &config); err != nil {
		t.Fatal(err)
	}
	outbound := config["outbounds"].([]any)[0].(map[string]any)
	if outbound["type"] != "hysteria2" || outbound["password"] != "secret" || outbound["server_port"].(float64) != 8443 {
		t.Fatalf("outbound = %#v", outbound)
	}
	tls := outbound["tls"].(map[string]any)
	if tls["server_name"] != "sni.example" || tls["insecure"] != true {
		t.Fatalf("tls = %#v", tls)
	}
	if obfs := outbound["obfs"].(map[string]any); obfs["type"] != "salamander" || obfs["password"] != "ob" {
		t.Fatalf("obfs = %#v", obfs)
	}
	tuic := mustInfo(t, "tuic://11111111-1111-1111-1111-111111111111:pw@1.2.3.4:443?congestion_control=bbr")
	if _, err := ClientConfig(tuic, 2080); err != nil {
		t.Fatal(err)
	}
	var unsupported *xray.UnsupportedError
	if _, err := ClientConfig(mustInfo(t, "trojan://pw@example.com:443"), 2080); !errors.As(err, &unsupported) {
		t.Fatalf("trojan must be unsupported by the sing-box runner, got %v", err)
	}
	if _, err := ClientConfig(mustInfo(t, "hysteria2://pw@example.com:443?obfs=unknown"), 2080); !errors.As(err, &unsupported) {
		t.Fatalf("unknown obfs must be unsupported, got %v", err)
	}
}

func TestRunnerProbesThroughProcess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer server.Close()
	t.Setenv("FAKE_SING_BOX_MODE", "socks")
	runner := &Runner{Binary: os.Args[0], ProbeURLs: []string{server.URL}, Timeout: 5 * time.Second, WorkDir: t.TempDir()}
	called := false
	latency, err := runner.ProbeTunnel(context.Background(), mustInfo(t, "tuic://11111111-1111-1111-1111-111111111111:pw@example.com:443"), func(ctx context.Context, client *http.Client) {
		called = true
	})
	if err != nil || latency <= 0 || !called {
		t.Fatalf("latency=%v err=%v tunnel fn called=%v", latency, err, called)
	}
	if entries, _ := os.ReadDir(runner.WorkDir); len(entries) != 0 {
		t.Fatalf("temporary config files left behind: %d", len(entries))
	}
}

func TestRunnerReportsCrash(t *testing.T) {
	t.Setenv("FAKE_SING_BOX_MODE", "crash")
	runner := &Runner{Binary: os.Args[0], ProbeURLs: []string{"http://127.0.0.1:1"}, Timeout: time.Second, WorkDir: t.TempDir()}
	if _, err := runner.ProbeTunnel(context.Background(), mustInfo(t, "hy2://pw@example.com:443"), nil); err == nil {
		t.Fatal("a crashing sing-box must fail the probe")
	}
}

func TestFindBinaryUsesEnvironment(t *testing.T) {
	t.Setenv("SING_BOX_PATH", os.Args[0])
	if got := FindBinary(""); got != os.Args[0] {
		t.Fatalf("FindBinary = %q", got)
	}
}
