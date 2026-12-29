package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// Bug 1: the old hash summed bytes, so content whose lines were only
// reordered (same bytes, same length) hashed the same and the update was
// missed.
func TestHashContentDetectsReorderedLines(t *testing.T) {
	a := []byte("vless://a@example.com:443#one\nvless://b@example.com:443#two\n")
	b := []byte("vless://b@example.com:443#two\nvless://a@example.com:443#one\n")
	if hashContent(a) == hashContent(b) {
		t.Fatalf("reordered content has the same hash %q", hashContent(a))
	}
	if hashContent(a) != hashContent(append([]byte(nil), a...)) {
		t.Fatal("hash is not deterministic")
	}
	if !strings.HasPrefix(hashContent(a), "sha256:") || len(hashContent(a)) != len("sha256:")+64 {
		t.Fatalf("hash = %q; want sha256:<64 hex>", hashContent(a))
	}
}

func TestUpdateSubscriptionNoticesReorderedContent(t *testing.T) {
	cs := &contentServer{}
	server := httptest.NewServer(cs)
	defer server.Close()
	u := newTestUpdater(t)
	sub := domain.Source{URL: server.URL + "/sub", Enabled: true}

	cs.set(http.StatusOK, "vless://id@example.com:443?security=tls&type=ws#one\ntrojan://secret@b.example.com:443?sni=b.example.com#two\n")
	if err := u.updateSubscription(context.Background(), sub); err != nil {
		t.Fatal(err)
	}
	cs.set(http.StatusOK, "trojan://secret@b.example.com:443?sni=b.example.com#two\nvless://id@example.com:443?security=tls&type=ws#one\n")
	if err := u.updateSubscription(context.Background(), sub); err != nil {
		t.Fatal(err)
	}
	if state, _ := u.GetState(sub.URL); !state.Updated {
		t.Fatalf("reordered subscription not detected as updated: %+v", state)
	}
}

// State written by older versions stores the legacy "sum-length" hash. The
// same content must not be reported as a change just because the hash
// format changed; the stored hash is migrated instead.
func TestLegacyHashInStateIsMigratedWithoutFalseUpdate(t *testing.T) {
	body := "vless://id@example.com:443?security=tls&type=ws#one\n"
	cs := &contentServer{}
	cs.set(http.StatusOK, body)
	server := httptest.NewServer(cs)
	defer server.Close()
	u := newTestUpdater(t)
	sub := domain.Source{URL: server.URL + "/sub", Enabled: true}
	u.states[domain.SourceID(sub.URL)] = SubscriptionState{Source: domain.SourceID(sub.URL), LastHash: legacyHashContent([]byte(body)), LastConfigs: 1}

	if err := u.updateSubscription(context.Background(), sub); err != nil {
		t.Fatal(err)
	}
	state, _ := u.GetState(sub.URL)
	if state.Updated {
		t.Fatalf("unchanged content flagged as updated after the hash format change: %+v", state)
	}
	if state.LastHash != hashContent([]byte(body)) {
		t.Fatalf("legacy hash not migrated: %q", state.LastHash)
	}

	// A real change after migration is still detected.
	cs.set(http.StatusOK, body+"trojan://secret@b.example.com:443?sni=b.example.com#two\n")
	if err := u.updateSubscription(context.Background(), sub); err != nil {
		t.Fatal(err)
	}
	if state, _ := u.GetState(sub.URL); !state.Updated {
		t.Fatalf("change after migration missed: %+v", state)
	}
}

func TestLegacyHashFormatIsRecognised(t *testing.T) {
	if !isLegacyHash("6969-3") || isLegacyHash(hashContent([]byte("abc"))) || isLegacyHash("") || isLegacyHash("12-x") {
		t.Fatal("isLegacyHash misclassified a hash")
	}
	if legacyHashContent([]byte("abc")) != "294-3" {
		t.Fatalf("legacyHashContent = %q; want the old format 294-3", legacyHashContent([]byte("abc")))
	}
}
