package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
)

func TestServeReportStaysInsideReportsDir(t *testing.T) {
	root := t.TempDir()
	paths := config.DefaultPaths(root)
	if err := os.MkdirAll(filepath.Join(paths.ReportsDir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.ReportsDir, "ok.md"), []byte("report"), 0o644); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(root, "secret.txt")
	if err := os.WriteFile(secret, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(paths.ReportsDir, "link.md")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	handler := NewAPIHandler(paths)
	cases := map[string]int{
		"/reports/ok.md":            http.StatusOK,
		"/reports/link.md":          http.StatusNotFound,
		"/reports/sub":              http.StatusNotFound,
		"/reports/..%2Fsecret.txt":  http.StatusNotFound,
		"/reports/sub/../../secret": http.StatusNotFound,
		"/reports/missing.md":       http.StatusNotFound,
	}
	for target, want := range cases {
		recorder := httptest.NewRecorder()
		handler.ServeReport(recorder, httptest.NewRequest(http.MethodGet, target, nil))
		if recorder.Code != want {
			t.Errorf("GET %s = %d; want %d", target, recorder.Code, want)
		}
	}
}
