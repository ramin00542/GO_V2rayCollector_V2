package fetch

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientRejectsOversizedBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write([]byte("12345"))
	}))
	defer server.Close()
	config := DefaultConfig()
	config.MaxBodyBytes = 4
	client, err := NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get(context.Background(), server.URL, nil); err == nil {
		t.Fatal("oversized body was accepted")
	}
}

func TestLimiterHonorsCancellation(t *testing.T) {
	limiter, err := NewLimiter(1)
	if err != nil {
		t.Fatal(err)
	}
	defer limiter.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if err := limiter.Wait(ctx); err == nil || !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("unexpected cancellation error: %v", err)
	}
	if time.Since(start) > 100*time.Millisecond {
		t.Fatal("cancelled limiter waited")
	}
}

func TestPublicOnlyRefusesLoopback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer server.Close()
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	cfg := DefaultConfig()
	cfg.PublicOnly = true
	cfg.Retries = 0
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get(context.Background(), server.URL, nil); err == nil || !errors.Is(err, ErrNonPublicAddress) {
		t.Fatalf("Get(loopback) error = %v; want ErrNonPublicAddress", err)
	}
}

func TestIsPublicIP(t *testing.T) {
	for ip, want := range map[string]bool{
		"1.1.1.1": true, "8.8.8.8": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.1.2.3": false, "192.168.1.1": false, "172.16.0.1": false,
		"169.254.169.254": false, "100.64.0.1": false, "0.0.0.0": false, "::1": false, "fe80::1": false, "fd00::1": false,
	} {
		if got := IsPublicIP(net.ParseIP(ip)); got != want {
			t.Errorf("IsPublicIP(%s) = %v; want %v", ip, got, want)
		}
	}
}
