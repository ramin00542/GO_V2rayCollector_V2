package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

type RunResult struct {
	StartedAt  time.Time
	FinishedAt time.Time
	NewConfigs int
	Requests   int
	Succeeded  int
	Failed     int
	Accepted   int
	Rejected   int
	BytesRead  int
	// SkippedWeb counts http(s) web/subscription links skipped as not
	// configs; they are no longer part of Rejected.
	SkippedWeb int
	// HeldHTTPProxies counts http(s) proxies with credentials kept in
	// state but not published (output.publish_http_proxies is off).
	HeldHTTPProxies int
}

// Legacy reports that older versions wrote. They duplicated other pages
// (links.md and manifest.json -> reports/README.md, channels_report.md and
// sources_report.md -> channels-health.md / sources-health.md,
// discovery_report.md -> collector_stats.md) and are deleted on every run.
var Legacy = []string{"links.md", "manifest.json", "channels_report.md", "sources_report.md", "discovery_report.md"}

// HistoryRows caps reports/history.csv (about two weeks at one run per 20
// minutes), so it does not grow forever.
const HistoryRows = 1000

// Write refreshes reports/collector_stats.md and reports/history.csv and
// removes the legacy report files.
func Write(paths config.Paths, result RunResult, candidates state.CandidateData) error {
	if err := os.MkdirAll(paths.ReportsDir, 0755); err != nil {
		return err
	}
	for _, name := range Legacy {
		if err := os.Remove(filepath.Join(paths.ReportsDir, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := writeCollector(filepath.Join(paths.ReportsDir, "collector_stats.md"), result, candidates); err != nil {
		return err
	}
	return appendHistory(filepath.Join(paths.ReportsDir, "history.csv"), result, HistoryRows)
}

func writeCollector(path string, r RunResult, data state.CandidateData) error {
	body := fmt.Sprintf("# Collector Statistics\n\n## Run\n\n| Metric | Value |\n|---|---:|\n| Started (UTC) | `%s` |\n| Finished (UTC) | `%s` |\n| New fingerprints | `%d` |\n| Requests | `%d` |\n| Successful requests | `%d` |\n| Failed requests | `%d` |\n| Accepted configs | `%d` |\n| Rejected candidates | `%d` |\n| Bytes read | `%d` |\n", r.StartedAt.Format(time.RFC3339), r.FinishedAt.Format(time.RFC3339), r.NewConfigs, r.Requests, r.Succeeded, r.Failed, r.Accepted, r.Rejected, r.BytesRead)
	body += fmt.Sprintf("| Skipped web/subscription links (not configs) | `%d` |\n| HTTP/HTTPS proxies with credentials (held, not published) | `%d` |\n", r.SkippedWeb, r.HeldHTTPProxies)
	counts := map[state.CandidateStatus]int{}
	for _, c := range data.Candidates {
		counts[c.Status]++
	}
	body += "\n## Discovery Queue\n\n| Status | Count |\n|---|---:|\n"
	for _, s := range []state.CandidateStatus{state.CandidatePending, state.CandidateQualified, state.CandidatePromoted, state.CandidateNoConfig, state.CandidateNotFound, state.CandidateUnknown, state.CandidateExpired} {
		body += fmt.Sprintf("| %s | `%d` |\n", s, counts[s])
	}
	body += "\nRun history: [history.csv](history.csv). Links for users: [README.md](README.md).\n"
	return os.WriteFile(path, []byte(body), 0644)
}

func appendHistory(path string, r RunResult, maxRows int) error {
	const header = "timestamp,new_fingerprints,requests,succeeded,failed,accepted,rejected"
	var rows []string
	if content, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Split(string(content), "\n") {
			if line = strings.TrimSpace(line); line != "" && line != header {
				rows = append(rows, line)
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	rows = append(rows, fmt.Sprintf("%s,%d,%d,%d,%d,%d,%d", r.FinishedAt.Format(time.RFC3339), r.NewConfigs, r.Requests, r.Succeeded, r.Failed, r.Accepted, r.Rejected))
	if maxRows > 0 && len(rows) > maxRows {
		rows = rows[len(rows)-maxRows:]
	}
	return os.WriteFile(path, []byte(header+"\n"+strings.Join(rows, "\n")+"\n"), 0644)
}
