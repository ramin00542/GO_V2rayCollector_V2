package cdn

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteTempUsesPrivateDirectoryAndCleansUp(t *testing.T) {
	first, cleanFirst, err := writeTemp("subscription.txt", []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	second, cleanSecond, err := writeTemp("subscription.txt", []byte("b"))
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("two uploads share one temp path %s", first)
	}
	if filepath.Base(first) != "subscription.txt" {
		t.Errorf("file name not kept: %s", first)
	}
	if filepath.Dir(first) == filepath.Clean(os.TempDir()) {
		t.Errorf("file written directly into the shared temp directory: %s", first)
	}
	if got, _ := os.ReadFile(second); string(got) != "b" {
		t.Errorf("content = %q", got)
	}
	cleanFirst()
	cleanSecond()
	if _, err := os.Stat(filepath.Dir(first)); !os.IsNotExist(err) {
		t.Errorf("temp directory left behind: %v", err)
	}
	escaped, cleanEscaped, err := writeTemp("../../escape.txt", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanEscaped()
	if filepath.Base(filepath.Dir(escaped)) == "" || filepath.Base(escaped) != "escape.txt" {
		t.Errorf("name with directories not reduced to its base: %s", escaped)
	}
}
