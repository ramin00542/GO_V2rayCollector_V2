package site

import (
	"testing"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/quality"
)

// The page text quotes site.ChunkSize; the files are cut by quality.ChunkSize.
func TestChunkSizeMatchesQuality(t *testing.T) {
	if ChunkSize != quality.ChunkSize {
		t.Fatalf("site.ChunkSize %d != quality.ChunkSize %d", ChunkSize, quality.ChunkSize)
	}
}
