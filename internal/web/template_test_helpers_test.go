package web

import (
	"fmt"
	"os"
	"path/filepath"
)

// readRepoTemplate reads a template from web/templates relative to the
// package directory. Tests run in internal/web, so the repository root is
// two levels up.
func readRepoTemplate(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "templates", name))
	if err != nil {
		return "", fmt.Errorf("template %s: %w", name, err)
	}
	return string(data), nil
}
