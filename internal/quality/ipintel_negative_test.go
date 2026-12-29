package quality

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// Transient resolver failures (timeouts, SERVFAIL) must not be remembered
// for the full host-cache ttl, while NXDOMAIN may be.
func TestResolveHostsDoesNotCacheTransientFailures(t *testing.T) {
	store := OpenIntel(t.TempDir() + "/ipintel.json")
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	ttl := 24 * time.Hour

	var calls atomic.Int32
	transient := func(context.Context, string) ([]net.IP, error) {
		calls.Add(1)
		return nil, &net.DNSError{Err: "i/o timeout", Name: "flaky.example", IsTimeout: true}
	}
	if got := store.ResolveHosts(context.Background(), []string{"flaky.example"}, transient, ttl, now); len(got) != 0 {
		t.Fatalf("transient failure returned %v", got)
	}
	if _, cached := store.Data.Hosts["flaky.example"]; cached {
		t.Fatal("transient resolver failure was cached for the full ttl")
	}
	// A retry one minute later must ask the resolver again.
	if _, cached := store.Data.Hosts["flaky.example"]; cached {
		t.Fatal("host still cached")
	}
	store.ResolveHosts(context.Background(), []string{"flaky.example"}, transient, ttl, now.Add(time.Minute))
	if calls.Load() != 2 {
		t.Fatalf("lookup called %d times, want 2 (no negative cache for transient errors)", calls.Load())
	}

	var nxCalls atomic.Int32
	nxdomain := func(context.Context, string) ([]net.IP, error) {
		nxCalls.Add(1)
		return nil, &net.DNSError{Err: "no such host", Name: "gone.example", IsNotFound: true}
	}
	store.ResolveHosts(context.Background(), []string{"gone.example"}, nxdomain, ttl, now)
	entry, ok := store.Data.Hosts["gone.example"]
	if !ok || entry.IP != "" {
		t.Fatalf("NXDOMAIN entry = %+v (present=%v), want cached empty result", entry, ok)
	}
	store.ResolveHosts(context.Background(), []string{"gone.example"}, nxdomain, ttl, now.Add(time.Minute))
	if nxCalls.Load() != 1 {
		t.Fatalf("NXDOMAIN lookup called %d times, want 1 (negative result is cached)", nxCalls.Load())
	}

	// A non-DNS error is treated as transient too.
	generic := errors.New("resolver unavailable")
	if isPermanentLookupFailure(generic) {
		t.Fatal("generic error must not be treated as a permanent lookup failure")
	}
}
