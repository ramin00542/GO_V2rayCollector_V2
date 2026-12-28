package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Bug 3: WithFields returned a logger that dropped the fields.
func TestWithFieldsText(t *testing.T) {
	var buf bytes.Buffer
	base := newBufferLogger(&buf)
	child := base.WithFields(Fields{"component": "updater", "run": 7})
	child.Info("tick", "run", 8) // a call-site field wins over the stored one

	line := buf.String()
	if !strings.Contains(line, "component=updater") || !strings.Contains(line, "run=8") || strings.Contains(line, "run=7") {
		t.Fatalf("child line = %q", line)
	}

	buf.Reset()
	base.Info("plain")
	if strings.Contains(buf.String(), "component=") {
		t.Fatalf("parent logger picked up the child's fields: %q", buf.String())
	}
}

func TestWithFieldsJSONAndNesting(t *testing.T) {
	var buf bytes.Buffer
	base := newBufferLogger(&buf)
	base.SetFormat("json")
	child := base.WithFields(Fields{"a": 1}).WithFields(Fields{"b": "x"})
	child.Warn("nested")

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["a"] != float64(1) || entry["b"] != "x" || entry["message"] != "nested" {
		t.Fatalf("entry = %#v", entry)
	}
}

func TestWithFieldsDoesNotShareMapWithCaller(t *testing.T) {
	var buf bytes.Buffer
	f := Fields{"k": "before"}
	child := newBufferLogger(&buf).WithFields(f)
	f["k"] = "after"
	child.Info("m")
	if !strings.Contains(buf.String(), "k=before") {
		t.Fatalf("logger kept a reference to the caller's map: %q", buf.String())
	}
}

// Parent and child write to the same outputs, so their lines must not
// interleave either.
func TestParentAndChildShareTheWriteLock(t *testing.T) {
	var buf bytes.Buffer
	base := newBufferLogger(&buf)
	child := base.WithFields(Fields{"c": 1})
	var wg sync.WaitGroup
	for _, l := range []*Logger{base, child, base, child} {
		wg.Add(1)
		go func(l *Logger) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				l.Info("line")
			}
		}(l)
	}
	wg.Wait()
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 400 {
		t.Fatalf("got %d lines; want 400", len(lines))
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "[") || !strings.Contains(line, "[INFO] line") {
			t.Fatalf("broken line %q", line)
		}
	}
}

// Bug 4: log read l.level without the lock; run with -race to see it.
func TestSetLevelWhileLoggingIsRaceFree(t *testing.T) {
	var buf bytes.Buffer
	l := newBufferLogger(&buf)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			l.SetLevel(LogLevel(i % 4))
			l.SetFormat([]string{"text", "json"}[i%2])
			l.SetColors(i%2 == 0)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			l.Error("e", "i", i)
		}
	}()
	wg.Wait()
	// Error is at or above every level set above, so every line is written.
	if n := strings.Count(buf.String(), "\n"); n != 500 {
		t.Fatalf("wrote %d lines; want 500", n)
	}
}

// Bug 5: rotation names had one-second resolution, so a second rotation in
// the same second reopened (appended to) the same file and reset the size
// counter, letting the file grow past maxSize.
func TestRotatingFileWriterRotatesManyTimesInOneSecond(t *testing.T) {
	base := filepath.Join(t.TempDir(), "app")
	const maxSize = 100
	w, err := NewRotatingFileWriter(base, maxSize, 50)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	line := []byte(strings.Repeat("x", 39) + "\n") // 40 bytes: two lines per file
	start := time.Now()
	for i := 0; i < 20; i++ {
		if _, err := w.Write(line); err != nil {
			t.Fatal(err)
		}
	}
	if time.Since(start) > time.Second {
		t.Log("writes took over a second; the test still checks sizes")
	}
	files, _ := filepath.Glob(base + ".*.log")
	if len(files) != 10 {
		t.Fatalf("got %d files; want 10 (2 lines each): %v", len(files), files)
	}
	var total int64
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() > maxSize {
			t.Fatalf("%s is %d bytes, over maxSize %d", f, info.Size(), maxSize)
		}
		total += info.Size()
	}
	if total != int64(20*len(line)) {
		t.Fatalf("total written %d; want %d (no data lost)", total, 20*len(line))
	}
}

func TestRotatingFileWriterKeepsMaxFilesAndTheCurrentOne(t *testing.T) {
	base := filepath.Join(t.TempDir(), "app")
	w, err := NewRotatingFileWriter(base, 10, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for i := 0; i < 12; i++ {
		if _, err := fmt.Fprintf(w, "line-%02d\n", i); err != nil { // 8 bytes: one line per file
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(base + ".*.log")
	if len(files) != 3 {
		t.Fatalf("kept %d files; want 3: %v", len(files), files)
	}
	current := w.current.Name()
	found := false
	var all string
	for _, f := range files {
		if f == current {
			found = true
		}
		data, _ := os.ReadFile(f)
		all += string(data)
	}
	if !found {
		t.Fatalf("the file being written (%s) was removed", current)
	}
	for _, want := range []string{"line-09", "line-10", "line-11"} {
		if !strings.Contains(all, want) {
			t.Fatalf("newest line %s missing; kept: %q", want, all)
		}
	}
}

// A single write larger than maxSize goes to one file instead of creating
// an empty file first.
func TestRotatingFileWriterOversizedWrite(t *testing.T) {
	base := filepath.Join(t.TempDir(), "app")
	w, err := NewRotatingFileWriter(base, 10, 5)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if _, err := w.Write([]byte(strings.Repeat("y", 25))); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(base + ".*.log")
	for _, f := range files {
		if info, _ := os.Stat(f); info.Size() == 0 {
			t.Fatalf("empty file %s created by an oversized write: %v", f, files)
		}
	}
}
