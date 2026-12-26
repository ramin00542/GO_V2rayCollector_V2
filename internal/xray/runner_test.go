package xray

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestMain lets the test binary act as a fake xray: with FAKE_XRAY_MODE set
// it reads the generated config and serves a plain SOCKS5 proxy on the
// configured inbound port, which is enough to exercise the whole runner.
func TestMain(m *testing.M) {
	switch os.Getenv("FAKE_XRAY_MODE") {
	case "":
		os.Exit(m.Run())
	case "crash":
		os.Exit(1)
	case "socks":
		fakeXray()
	}
}

func fakeXray() {
	path := ""
	for i, arg := range os.Args {
		if arg == "-c" && i+1 < len(os.Args) {
			path = os.Args[i+1]
		}
	}
	content, err := os.ReadFile(path)
	if err != nil {
		os.Exit(2)
	}
	var config struct {
		Inbounds []struct {
			Port int `json:"port"`
		} `json:"inbounds"`
	}
	if json.Unmarshal(content, &config) != nil || len(config.Inbounds) != 1 {
		os.Exit(3)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(config.Inbounds[0].Port))
	if err != nil {
		os.Exit(4)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			os.Exit(0)
		}
		go serveSocks(conn)
	}
}

func serveSocks(conn net.Conn) {
	defer conn.Close()
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return
	}
	methods := make([]byte, header[1])
	if _, err := io.ReadFull(conn, methods); err != nil {
		return
	}
	conn.Write([]byte{5, 0})
	request := make([]byte, 4)
	if _, err := io.ReadFull(conn, request); err != nil {
		return
	}
	host := ""
	switch request[3] {
	case 1:
		ip := make([]byte, 4)
		io.ReadFull(conn, ip)
		host = net.IP(ip).String()
	case 3:
		size := make([]byte, 1)
		io.ReadFull(conn, size)
		name := make([]byte, size[0])
		io.ReadFull(conn, name)
		host = string(name)
	default:
		return
	}
	portBytes := make([]byte, 2)
	io.ReadFull(conn, portBytes)
	target, err := net.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(int(binary.BigEndian.Uint16(portBytes)))))
	if err != nil {
		conn.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer target.Close()
	conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	go io.Copy(target, conn)
	io.Copy(conn, target)
}

func TestRunnerProbesThroughXrayProcess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer server.Close()
	t.Setenv("FAKE_XRAY_MODE", "socks")
	runner := &Runner{Binary: os.Args[0], ProbeURLs: []string{server.URL + "/generate_204"}, Timeout: 5 * time.Second, WorkDir: t.TempDir()}
	info := mustInfo(t, "trojan://pw@example.com:443")
	latency, err := runner.Probe(context.Background(), info)
	if err != nil {
		t.Fatalf("probe failed: %v", err)
	}
	if latency <= 0 {
		t.Fatalf("expected a positive latency, got %v", latency)
	}
	entries, _ := os.ReadDir(runner.WorkDir)
	if len(entries) != 0 {
		t.Fatalf("temporary xray configs must be removed, found %d", len(entries))
	}
}

func TestRunnerReportsCrashedXray(t *testing.T) {
	t.Setenv("FAKE_XRAY_MODE", "crash")
	runner := &Runner{Binary: os.Args[0], ProbeURLs: []string{"http://127.0.0.1:1/"}, Timeout: time.Second, WorkDir: t.TempDir()}
	_, err := runner.Probe(context.Background(), mustInfo(t, "trojan://pw@example.com:443"))
	if err == nil || !strings.Contains(err.Error(), "exited") {
		t.Fatalf("expected an exited error, got %v", err)
	}
}

func TestRunnerRejectsUnsupportedLinkWithoutStartingXray(t *testing.T) {
	runner := &Runner{Binary: "/nonexistent/xray", Timeout: time.Second}
	_, err := runner.Probe(context.Background(), mustInfo(t, "hy2://pw@example.com:443"))
	if _, ok := err.(*UnsupportedError); !ok {
		t.Fatalf("expected UnsupportedError, got %v", err)
	}
}

func TestHTTPProbeStatusHandling(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer good.Close()
	if _, err := HTTPProbe(context.Background(), http.DefaultTransport, []string{bad.URL}, time.Second); err == nil {
		t.Fatal("HTTP 403 must fail the probe")
	}
	if _, err := HTTPProbe(context.Background(), http.DefaultTransport, []string{bad.URL, good.URL}, time.Second); err != nil {
		t.Fatalf("second probe URL should succeed: %v", err)
	}
}

func TestFindBinary(t *testing.T) {
	t.Setenv("PATH", "")
	t.Setenv("XRAY_PATH", "")
	if FindBinary("") != "" {
		t.Fatal("no binary expected")
	}
	t.Setenv("XRAY_PATH", os.Args[0])
	if FindBinary("/does/not/exist") != os.Args[0] {
		t.Fatal("XRAY_PATH should be used when the configured path is missing")
	}
}
