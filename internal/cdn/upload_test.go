package cdn

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

type recordingProvider struct {
	names []string
}

func (p *recordingProvider) Upload(_ context.Context, filePath string, _ []byte) (string, error) {
	p.names = append(p.names, filepath.Base(filePath))
	return "id-" + filepath.Base(filePath), nil
}
func (p *recordingProvider) Delete(context.Context, string) error    { return nil }
func (p *recordingProvider) List(context.Context) ([]CDNFile, error) { return nil, nil }
func (p *recordingProvider) GetURL(fileID string) string             { return "https://cdn.example/" + fileID }
func (p *recordingProvider) GetName() string                         { return "fake" }

// Uploaded subscription files are named after the source ID: the uploaded
// name becomes part of a CDN URL, and the subscription link can carry a
// personal token.
func TestUploadSubscriptionNamesUseSourceID(t *testing.T) {
	const secret = "SECRET-TOKEN-77"
	subURL := "https://panel.example.com/sub/" + secret
	provider := &recordingProvider{}
	m := &CDNManager{providers: map[string]CDNProvider{"fake": provider}, cache: map[string]CDNFile{}}

	files, err := m.UploadSubscription(context.Background(), subURL, []string{
		"vless://one@example.com:443#a",
		"trojan://two@example.com:443#b",
	})
	if err != nil {
		t.Fatalf("UploadSubscription: %v", err)
	}
	if len(files) != 2 || len(provider.names) != 2 {
		t.Fatalf("uploaded %d files (%v), want 2", len(files), provider.names)
	}
	want := []string{
		"sub_" + domain.SourceID(subURL) + "_config_1.txt",
		"sub_" + domain.SourceID(subURL) + "_config_2.txt",
	}
	for i, name := range want {
		if provider.names[i] != name || files[i].Name != name {
			t.Fatalf("upload %d = %q / %q, want %q", i, provider.names[i], files[i].Name, name)
		}
		if strings.Contains(files[i].URL, secret) || strings.Contains(files[i].URL, "panel.example.com") {
			t.Fatalf("uploaded URL leaks the subscription URL: %q", files[i].URL)
		}
	}
}
