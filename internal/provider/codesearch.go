package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// CodeSearcher finds public subscription files with the GitHub code search
// API. It needs a token: the API refuses anonymous code search.
type CodeSearcher struct {
	HTTP    *http.Client
	APIBase string
	Token   string
}

type codeSearchResponse struct {
	Items []struct {
		Path       string `json:"path"`
		Repository struct {
			FullName string `json:"full_name"`
			Private  bool   `json:"private"`
			Fork     bool   `json:"fork"`
		} `json:"repository"`
	} `json:"items"`
}

// PickQuery rotates through the queries, one per 20-minute slot, so each
// run spends a single search request (the API allows 10 per minute).
func PickQuery(queries []string, now time.Time) string {
	if len(queries) == 0 {
		return ""
	}
	return queries[int(now.Unix()/1200)%len(queries)]
}

// Search runs one query and returns raw.githubusercontent.com URLs of the
// matching files (HEAD of the default branch, so promoted sources follow
// updates).
func (c *CodeSearcher) Search(ctx context.Context, query string, limit int) ([]domain.DiscoveredLink, error) {
	if c == nil || c.Token == "" {
		return nil, fmt.Errorf("no GitHub token: code search disabled")
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	base := c.APIBase
	if base == "" {
		base = "https://api.github.com"
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	endpoint := fmt.Sprintf("%s/search/code?q=%s&per_page=%d", strings.TrimRight(base, "/"), url.QueryEscape(query), limit)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("Authorization", "Bearer "+c.Token)
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	request.Header.Set("User-Agent", "GO_V2rayCollector_V2")
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub code search HTTP %d", response.StatusCode)
	}
	var decoded codeSearchResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, fmt.Errorf("decode GitHub code search: %w", err)
	}
	seen := map[string]bool{}
	out := []domain.DiscoveredLink{}
	for _, item := range decoded.Items {
		if item.Repository.Private || item.Repository.FullName == "" || item.Path == "" {
			continue
		}
		escaped := make([]string, 0)
		for _, segment := range strings.Split(item.Path, "/") {
			escaped = append(escaped, url.PathEscape(segment))
		}
		raw := "https://raw.githubusercontent.com/" + item.Repository.FullName + "/HEAD/" + strings.Join(escaped, "/")
		normalized, ok := SubscriptionCandidate(raw)
		if !ok || seen[normalized] {
			continue
		}
		seen[normalized] = true
		out = append(out, domain.DiscoveredLink{Kind: domain.DiscoverySource, Value: normalized})
	}
	return out, nil
}
