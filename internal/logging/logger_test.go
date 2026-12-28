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

// newBufferLogger returns a logger that writes only to buf, without colours.
func newBufferLogger(buf *bytes.Buffer) *Logger {
	l := NewLogger()
	l.outputs = nil
	l.AddOutput(buf)
	l.SetColors(false)
	return l
}

func TestLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	l := newBufferLogger(&buf)
	l.SetLevel(LevelWarn)

	l.Debug("debug line")
	l.Info("info line")
	l.Warn("warn line")
	l.Error("error line")

	out := buf.String()
	for _, hidden := range []string{"debug line", "info line"} {
		if strings.Contains(out, hidden) {
			t.Fatalf("message below the level was written: %q", out)
		}
	}
	for _, shown := range []string{"[WARN] warn line", "[ERROR] error line"} {
		if !strings.Contains(out, shown) {
			t.Fatalf("missing %q in %q", shown, out)
		}
	}
}

func TestTextFormatFieldsAndNoColour(t *testing.T) {
	var buf bytes.Buffer
	l := newBufferLogger(&buf)
	l.Info("fetched", "url", "https://example.com", "count", 3)

	line := strings.TrimSpace(buf.String())
	if strings.Contains(line, "\033[") {
		t.Fatalf("colours disabled but line has ANSI codes: %q", line)
	}
	if !strings.Contains(line, "[INFO] fetched") || !strings.Contains(line, "url=https://example.com") || !strings.Contains(line, "count=3") {
		t.Fatalf("text line = %q", line)
	}
	if !strings.HasPrefix(line, "[") {
		t.Fatalf("line does not start with the timestamp: %q", line)
	}
	ts := line[1:strings.Index(line, "]")]
	if _, err := time.Parse(time.RFC3339, ts); err != nil {
		t.Fatalf("timestamp %q is not RFC3339: %v", ts, err)
	}
}

func TestTextFormatWithColourResetsAtEnd(t *testing.T) {
	var buf bytes.Buffer
	l := newBufferLogger(&buf)
	l.SetColors(true)
	l.Error("bad")
	line := strings.TrimRight(buf.String(), "\n")
	if !strings.HasPrefix(line, LevelError.Color()) || !strings.HasSuffix(line, "\033[0m") {
		t.Fatalf("coloured line = %q", line)
	}
}

func TestJSONFormat(t *testing.T) {
	var buf bytes.Buffer
	l := newBufferLogger(&buf)
	l.SetFormat("json")
	l.Warn(`quote " and newline`+"\n", "source", "telegram", "n", 2)

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("output is not one JSON object: %v (%q)", err, buf.String())
	}
	if entry["level"] != "WARN" || entry["message"] != "quote \" and newline\n" || entry["source"] != "telegram" || entry["n"] != float64(2) {
		t.Fatalf("entry = %#v", entry)
	}
	if _, err := time.Parse(time.RFC3339, fmt.Sprint(entry["timestamp"])); err != nil {
		t.Fatalf("timestamp: %v", err)
	}
}

func TestOddFieldListDropsTheDanglingKey(t *testing.T) {
	var buf bytes.Buffer
	l := newBufferLogger(&buf)
	l.SetFormat("json")
	l.Info("msg", "a", 1, "dangling")

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["a"] != float64(1) {
		t.Fatalf("entry = %#v", entry)
	}
	if _, ok := entry["dangling"]; ok {
		t.Fatalf("dangling key without a value was logged: %#v", entry)
	}
}

func TestWritesToEveryOutput(t *testing.T) {
	var a, b bytes.Buffer
	l := NewMultiLogger(nil, LevelInfo, "text")
	l.SetColors(false)
	l.AddOutput(&a)
	l.AddOutput(&b)
	l.Info("both")
	if !strings.Contains(a.String(), "both") || !strings.Contains(b.String(), "both") {
		t.Fatalf("a=%q b=%q", a.String(), b.String())
	}
}

func TestConcurrentLoggingKeepsLinesWhole(t *testing.T) {
	var buf bytes.Buffer
	l := newBufferLogger(&buf)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				l.Info("line", "g", g, "i", i)
			}
		}(g)
	}
	wg.Wait()
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 400 {
		t.Fatalf("got %d lines; want 400", len(lines))
	}
	for _, line := range lines {
		if !strings.Contains(line, "[INFO] line") {
			t.Fatalf("interleaved or broken line: %q", line)
		}
	}
}

func TestAddFileOutputCreatesDirectoryAndAppends(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "app.log")
	for i := 0; i < 2; i++ {
		l := NewMultiLogger(nil, LevelInfo, "text")
		l.SetColors(false)
		if err := l.AddFileOutput(path); err != nil {
			t.Fatalf("AddFileOutput: %v", err)
		}
		l.Info(fmt.Sprintf("run %d", i))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "run 0") || !strings.Contains(string(data), "run 1") {
		t.Fatalf("file content = %q", data)
	}
}

func TestRotatingFileWriterRemovesOldestFiles(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "collector")
	// Four older rotated files with distinct modification times.
	old := time.Now().Add(-time.Hour)
	for i := 0; i < 4; i++ {
		p := fmt.Sprintf("%s.2026010%d_000000.log", base, i+1)
		if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
		mt := old.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(p, mt, mt); err != nil {
			t.Fatal(err)
		}
	}

	w, err := NewRotatingFileWriter(base, 1024, 3)
	if err != nil {
		t.Fatalf("NewRotatingFileWriter: %v", err)
	}
	defer w.Close()

	matches, _ := filepath.Glob(base + ".*.log")
	if len(matches) != 3 {
		t.Fatalf("kept %d files; want 3: %v", len(matches), matches)
	}
	for _, gone := range []string{base + ".20260101_000000.log", base + ".20260102_000000.log"} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("oldest file %s was not removed", gone)
		}
	}
	if _, err := w.Write([]byte("fresh\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}
}

func TestRotatingFileWriterDefaults(t *testing.T) {
	w, err := NewRotatingFileWriter(filepath.Join(t.TempDir(), "x"), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if w.maxSize != 10*1024*1024 || w.maxFiles != 5 {
		t.Fatalf("defaults maxSize=%d maxFiles=%d", w.maxSize, w.maxFiles)
	}
}

func TestLevelStrings(t *testing.T) {
	want := map[LogLevel]string{LevelDebug: "DEBUG", LevelInfo: "INFO", LevelWarn: "WARN", LevelError: "ERROR", LevelFatal: "FATAL", LogLevel(99): "UNKNOWN"}
	for level, s := range want {
		if level.String() != s {
			t.Fatalf("%d.String() = %q; want %q", level, level.String(), s)
		}
	}
}
