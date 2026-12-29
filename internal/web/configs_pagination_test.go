package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestGetConfigsPaginationBounds pins the /api/configs paging contract:
// a sane default, a hard upper bound, and an error for nonsense input. The
// old code turned limit=0 / negative / unparsable into "all entries" and let
// offset+limit overflow past the slice bounds.
func TestGetConfigsPaginationBounds(t *testing.T) {
	paths := newStatsFixture(t, 1000)
	h := NewAPIHandler(paths)

	cases := []struct {
		name       string
		limit      string
		offset     string
		wantCount  int
		wantErr    bool
		wantOffset int
	}{
		{name: "defaults", wantCount: defaultConfigsLimit},
		{name: "empty strings", limit: "", offset: "", wantCount: defaultConfigsLimit},
		{name: "explicit zero uses default", limit: "0", wantCount: defaultConfigsLimit},
		{name: "too large is capped", limit: "1000000", wantCount: maxConfigsLimit},
		{name: "negative limit is rejected", limit: "-1", wantErr: true},
		{name: "non numeric limit is rejected", limit: "abc", wantErr: true},
		{name: "overflowing limit is rejected", limit: "99999999999999999999999", wantErr: true},
		{name: "negative offset is rejected", offset: "-5", wantErr: true},
		{name: "non numeric offset is rejected", offset: "x", wantErr: true},
		{name: "huge offset returns empty page", limit: "100", offset: "999999", wantCount: 0},
		{name: "partial last page", limit: "100", offset: "950", wantCount: 50},
		{name: "offset at length", limit: "100", offset: "1000", wantCount: 0},
		{name: "max int offset does not panic", limit: "9223372036854775807", offset: "9223372036854775807", wantCount: 0},
		{name: "no overflow at the boundary", limit: "9223372036854775807", offset: "990", wantCount: 10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			configs, total, err := h.GetConfigs("", tc.limit, tc.offset)
			if tc.wantErr {
				if err == nil || !errors.Is(err, ErrInvalidPagination) {
					t.Fatalf("GetConfigs(%q, %q) err = %v; want ErrInvalidPagination", tc.limit, tc.offset, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("GetConfigs(%q, %q): %v", tc.limit, tc.offset, err)
			}
			if total != 1000 {
				t.Fatalf("total = %d; want 1000", total)
			}
			if len(configs) != tc.wantCount {
				t.Fatalf("len = %d; want %d", len(configs), tc.wantCount)
			}
		})
	}
}

func TestGetConfigsHandlerStatusCodes(t *testing.T) {
	paths := newStatsFixture(t, 700)
	h := NewAPIHandler(paths)
	handler := h.GetConfigsHandler(nil)

	// Bad pagination is a client error, not a 500.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/configs?limit=-1", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("limit=-1 status = %d; want 400", rec.Code)
	}

	// A huge limit is capped and the total is still reported.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/configs?limit=100000&offset=0", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("limit=100000 status = %d; want 200", rec.Code)
	}
	if got := rec.Header().Get("X-Total-Count"); got != "700" {
		t.Fatalf("X-Total-Count = %q; want 700", got)
	}
	var body []ConfigResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body) != maxConfigsLimit {
		t.Fatalf("len(body) = %d; want %d", len(body), maxConfigsLimit)
	}
}
