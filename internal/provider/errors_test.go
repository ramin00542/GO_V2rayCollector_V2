package provider

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/fetch"
)

func TestRecordErrorRedactsTheSourceURL(t *testing.T) {
	source := "https://panel.example.com:2096/sub/FAKEtoken0123456789abcdefFAKE"
	for _, err := range []error{
		&fetch.HTTPError{StatusCode: 404, URL: source},
		fmt.Errorf("Get %q: dial tcp 192.0.2.1:2096: connection refused", source),
		errors.New("redirected to https://other.example.com/sub/FAKEtoken0123456789abcdefOTHER"),
	} {
		result := domain.ProviderResult{SourceURL: source}
		recordError(&result, err)
		if strings.Contains(result.Error, "FAKEtoken") || strings.Contains(result.Error, "panel.example.com") {
			t.Fatalf("error keeps the URL: %q", result.Error)
		}
	}
	result := domain.ProviderResult{SourceURL: source}
	recordError(&result, &fetch.HTTPError{StatusCode: 404, URL: source})
	if result.HTTPStatus != 404 || !strings.Contains(result.Error, domain.SourceID(source)) {
		t.Fatalf("unexpected %d %q", result.HTTPStatus, result.Error)
	}
}
