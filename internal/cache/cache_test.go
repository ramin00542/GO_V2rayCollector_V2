package cache

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestSetGetAndExpiry(t *testing.T) {
	c, err := NewCache(t.TempDir(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	c.Set("a", []byte("1"))
	if v, ok := c.Get("a"); !ok || string(v) != "1" {
		t.Fatalf("Get(a) = %q, %v", v, ok)
	}

	c.SetWithTTL("b", []byte("2"), -time.Second)
	if _, ok := c.Get("b"); ok {
		t.Fatal("expired entry should not be returned")
	}

	c.Cleanup()
	if c.Size() != 1 {
		t.Fatalf("Size after Cleanup = %d, want 1", c.Size())
	}

	c.Delete("a")
	if _, ok := c.Get("a"); ok {
		t.Fatal("deleted entry should not be returned")
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	c, _ := NewCache(dir, time.Hour)
	c.Set("key", []byte("value"))
	if err := c.SaveToDisk("cache.json"); err != nil {
		t.Fatal(err)
	}

	loaded, _ := NewCache(dir, time.Hour)
	if err := loaded.LoadFromDisk("cache.json"); err != nil {
		t.Fatal(err)
	}
	if v, ok := loaded.Get("key"); !ok || string(v) != "value" {
		t.Fatalf("loaded Get = %q, %v", v, ok)
	}

	if err := loaded.LoadFromDisk("missing.json"); err != nil {
		t.Fatalf("missing file should not be an error: %v", err)
	}
}

func TestConcurrentAccess(t *testing.T) {
	c, _ := NewCache(t.TempDir(), time.Hour)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				c.Set("k", []byte{byte(i)})
				c.Get("k")
			}
		}(i)
	}
	wg.Wait()
}

func TestCachedFetcher(t *testing.T) {
	hc, _ := NewHTTPResponseCache(t.TempDir(), time.Hour)
	calls := 0
	f := NewCachedFetcher(func(ctx context.Context, url string) ([]byte, error) {
		calls++
		return []byte("body"), nil
	}, hc)

	for i := 0; i < 3; i++ {
		if b, err := f.Fetch(context.Background(), "https://example.com"); err != nil || string(b) != "body" {
			t.Fatalf("Fetch = %q, %v", b, err)
		}
	}
	if calls != 1 {
		t.Fatalf("fetch called %d times, want 1", calls)
	}
}

func TestGetOrLoadDoesNotCacheErrors(t *testing.T) {
	cc, _ := NewContextCache(t.TempDir(), time.Hour)
	want := errors.New("load failed")
	if _, err := cc.GetOrLoad(context.Background(), "k", func() ([]byte, error) { return nil, want }); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
	b, err := cc.GetOrLoad(context.Background(), "k", func() ([]byte, error) { return []byte("ok"), nil })
	if err != nil || string(b) != "ok" {
		t.Fatalf("GetOrLoad = %q, %v", b, err)
	}
}
