package state

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestCandidateStoreConcurrentResult(t *testing.T) {
	s, err := OpenCandidates(filepath.Join(t.TempDir(), "candidates.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := 0; i < 50; i++ {
		s.Observe(domain.DiscoveryChannel, fmt.Sprintf("ch%d", i), "test", now)
	}

	var wg sync.WaitGroup
	for _, c := range s.EligibleAll(domain.DiscoveryChannel, now, 14) {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			s.Result(id, CandidateQualified, now, 1, time.Hour)
			_ = s.Data()
		}(c.ID)
	}
	wg.Wait()

	promoted := 0
	for _, c := range s.Data().Candidates {
		if c.Status == CandidatePromoted {
			promoted++
		}
	}
	if promoted != 50 {
		t.Fatalf("promoted = %d, want 50", promoted)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
}
