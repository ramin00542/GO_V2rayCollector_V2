package domain

import "testing"

func TestSourceID(t *testing.T) {
	a := SourceID("https://example.com/sub.txt")
	if len(a) != 14 || a[:4] != "src-" || a != SourceID(" https://example.com/sub.txt ") {
		t.Fatalf("SourceID: %q", a)
	}
	if a == SourceID("https://example.com/other.txt") || SourceID("") != "" {
		t.Fatal("SourceID must differ per URL and be empty for none")
	}
}
