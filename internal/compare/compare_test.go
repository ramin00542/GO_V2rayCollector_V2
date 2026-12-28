package compare

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/tester"
)

func writeReport(t *testing.T, dir, name string, r tester.TestReport, mtime time.Time) string {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if !mtime.IsZero() {
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func result(value string, success, tested int, latency time.Duration) tester.ConfigTestResult {
	return tester.ConfigTestResult{ConfigValue: value, IsValid: true, TotalSuccess: success, TotalTested: tested, AverageLatency: latency}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func sampleReports() (tester.TestReport, tester.TestReport) {
	old := tester.TestReport{
		ValidConfigs:   4,
		WorkingConfigs: 2,
		ConfigResults: []tester.ConfigTestResult{
			result("keep-up", 1, 4, 200*time.Millisecond),   // 25% -> 75%
			result("keep-down", 4, 4, 100*time.Millisecond), // 100% -> 50%
			result("keep-same", 0, 2, 0),                    // 0% -> 0%
			result("lost", 2, 2, 300*time.Millisecond),
		},
		SiteStatistics: map[string]tester.SiteStatistics{
			"google":  {TotalTested: 10, SuccessRate: 40},
			"youtube": {TotalTested: 10, SuccessRate: 90},
			"gone":    {TotalTested: 5, SuccessRate: 100},
		},
	}
	newer := tester.TestReport{
		ValidConfigs:   4,
		WorkingConfigs: 3,
		ConfigResults: []tester.ConfigTestResult{
			result("keep-up", 3, 4, 150*time.Millisecond),
			result("keep-down", 2, 4, 400*time.Millisecond),
			result("keep-same", 0, 2, 0),
			result("new", 1, 1, 50*time.Millisecond),
		},
		SiteStatistics: map[string]tester.SiteStatistics{
			"google":  {TotalTested: 10, SuccessRate: 70},
			"youtube": {TotalTested: 10, SuccessRate: 60},
		},
	}
	return old, newer
}

func TestCompareReports(t *testing.T) {
	dir := t.TempDir()
	old, newer := sampleReports()
	p1 := writeReport(t, dir, "config_test_20260101.json", old, time.Time{})
	p2 := writeReport(t, dir, "config_test_20260102.json", newer, time.Time{})

	got, err := NewComparator(dir).CompareReports(p1, p2)
	if err != nil {
		t.Fatalf("CompareReports: %v", err)
	}

	if got.ConfigsAdded != 1 || got.ConfigsRemoved != 1 || got.ConfigsUnchanged != 3 {
		t.Fatalf("counts added=%d removed=%d unchanged=%d", got.ConfigsAdded, got.ConfigsRemoved, got.ConfigsUnchanged)
	}
	if len(got.NewConfigs) != 1 || got.NewConfigs[0] != "new" || len(got.LostConfigs) != 1 || got.LostConfigs[0] != "lost" {
		t.Fatalf("new=%v lost=%v", got.NewConfigs, got.LostConfigs)
	}

	if len(got.ImprovedConfigs) != 1 || got.ImprovedConfigs[0].Config != "keep-up" {
		t.Fatalf("improved = %+v", got.ImprovedConfigs)
	}
	up := got.ImprovedConfigs[0]
	if !near(up.OldRate, 25) || !near(up.NewRate, 75) || !near(up.Change, 50) || !near(up.OldLatency, 200) || !near(up.NewLatency, 150) || !near(up.LatencyDiff, -50) {
		t.Fatalf("keep-up change = %+v", up)
	}
	if len(got.DeclinedConfigs) != 1 || got.DeclinedConfigs[0].Config != "keep-down" || !near(got.DeclinedConfigs[0].Change, -50) {
		t.Fatalf("declined = %+v", got.DeclinedConfigs)
	}

	if s, ok := got.SiteImprovements["google"]; !ok || !near(s.Change, 30) || s.OldAccessible != 4 || s.NewAccessible != 7 {
		t.Fatalf("google = %+v (ok=%v)", s, ok)
	}
	if s, ok := got.SiteDeclines["youtube"]; !ok || !near(s.Change, -30) {
		t.Fatalf("youtube = %+v (ok=%v)", s, ok)
	}
	if _, ok := got.SiteDeclines["gone"]; ok {
		t.Fatal("a site missing from the newer report was counted as a decline")
	}

	// 3/4 - 2/4 working = +25 percentage points.
	if !near(got.OverallSuccessRateChange, 25) {
		t.Fatalf("OverallSuccessRateChange = %v", got.OverallSuccessRateChange)
	}
	// Average latency of configs with at least one success:
	// old (200+100+300)/3 = 200 ms, new (150+400+50)/3 = 200 ms.
	if !near(got.AverageLatencyChange, 0) {
		t.Fatalf("AverageLatencyChange = %v", got.AverageLatencyChange)
	}

	if got.Time1.Format("2006-01-02") != "2026-01-01" || got.Time2.Format("2006-01-02") != "2026-01-02" {
		t.Fatalf("times = %v, %v", got.Time1, got.Time2)
	}
}

func TestCompareReportsZeroTestedDoesNotDivideByZero(t *testing.T) {
	dir := t.TempDir()
	empty := tester.TestReport{ConfigResults: []tester.ConfigTestResult{result("x", 0, 0, 0)}}
	p1 := writeReport(t, dir, "a.json", empty, time.Time{})
	p2 := writeReport(t, dir, "b.json", empty, time.Time{})
	got, err := NewComparator(dir).CompareReports(p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	if math.IsNaN(got.OverallSuccessRateChange) || math.IsInf(got.OverallSuccessRateChange, 0) || len(got.ImprovedConfigs)+len(got.DeclinedConfigs) != 0 {
		t.Fatalf("result = %+v", got)
	}
}

func TestCompareReportsMissingOrInvalidFile(t *testing.T) {
	dir := t.TempDir()
	good := writeReport(t, dir, "good.json", tester.TestReport{}, time.Time{})
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewComparator(dir)
	if _, err := c.CompareReports(filepath.Join(dir, "missing.json"), good); err == nil {
		t.Fatal("missing first report was accepted")
	}
	if _, err := c.CompareReports(good, bad); err == nil {
		t.Fatal("invalid second report was accepted")
	}
}

func TestCompareLatestUsesTheTwoNewestFiles(t *testing.T) {
	dir := t.TempDir()
	base := time.Now().Add(-time.Hour)
	old, newer := sampleReports()
	writeReport(t, dir, "config_test_a.json", tester.TestReport{}, base)
	writeReport(t, dir, "config_test_b.json", old, base.Add(time.Minute))
	writeReport(t, dir, "config_test_c.json", newer, base.Add(2*time.Minute))
	writeReport(t, dir, "other.json", tester.TestReport{}, base.Add(3*time.Minute)) // not a test report

	got, err := NewComparator(dir).CompareLatest()
	if err != nil {
		t.Fatalf("CompareLatest: %v", err)
	}
	// Newest first: compares c (first) against b (second).
	if got.Report1Name != "config_test_c.json" || got.Report2Name != "config_test_b.json" {
		t.Fatalf("compared %s with %s", got.Report1Name, got.Report2Name)
	}
}

func TestCompareLatestAndAllNeedTwoReports(t *testing.T) {
	dir := t.TempDir()
	writeReport(t, dir, "config_test_only.json", tester.TestReport{}, time.Time{})
	c := NewComparator(dir)
	if _, err := c.CompareLatest(); err == nil {
		t.Fatal("CompareLatest with one report succeeded")
	}
	if _, err := c.CompareAll(); err == nil {
		t.Fatal("CompareAll with one report succeeded")
	}
}

func TestCompareAllComparesConsecutivePairsOldestFirst(t *testing.T) {
	dir := t.TempDir()
	base := time.Now().Add(-time.Hour)
	for i, name := range []string{"config_test_1.json", "config_test_2.json", "config_test_3.json"} {
		writeReport(t, dir, name, tester.TestReport{}, base.Add(time.Duration(i)*time.Minute))
	}
	got, err := NewComparator(dir).CompareAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Report1Name != "config_test_1.json" || got[0].Report2Name != "config_test_2.json" || got[1].Report2Name != "config_test_3.json" {
		t.Fatalf("pairs = %+v", got)
	}
}

func TestGenerateTrendReport(t *testing.T) {
	c := NewComparator("")
	if r := c.GenerateTrendReport(nil); r.Trends != nil || len(r.Comparisons) != 0 {
		t.Fatalf("empty trend report = %+v", r)
	}
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	comps := []ComparisonResult{
		{Time1: t1, ConfigsAdded: 3, ConfigsRemoved: 1, OverallSuccessRateChange: 10, AverageLatencyChange: -20,
			ImprovedConfigs: []ConfigChange{{Config: "a", Change: 20}, {Config: "s", Change: 4}}},
		{Time2: t3, ConfigsAdded: 0, ConfigsRemoved: 2, OverallSuccessRateChange: -4, AverageLatencyChange: 10,
			ImprovedConfigs: []ConfigChange{{Config: "a", Change: 10}},
			DeclinedConfigs: []ConfigChange{{Config: "d", Change: -30}, {Config: "s", Change: -2}}},
	}
	r := c.GenerateTrendReport(comps)
	if !r.StartTime.Equal(t1) || !r.EndTime.Equal(t3) {
		t.Fatalf("window %v..%v", r.StartTime, r.EndTime)
	}
	if r.TotalConfigChange != 0 || !near(r.AverageSuccessRateChange, 3) || !near(r.AverageLatencyChange, -5) {
		t.Fatalf("totals = %+v", r)
	}
	want := map[string]struct {
		avg   float64
		trend string
		n     int
	}{"a": {15, "improving", 2}, "d": {-30, "declining", 1}, "s": {1, "stable", 2}}
	for name, w := range want {
		tr, ok := r.Trends[name]
		if !ok || !near(tr.AverageChange, w.avg) || tr.Trend != w.trend || tr.DataPoints != w.n {
			t.Fatalf("trend %s = %+v (ok=%v); want %+v", name, tr, ok, w)
		}
	}
}

func TestSaveComparisonWritesJSONAtomically(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "cmp.json")
	in := ComparisonResult{Report1Name: "a", Report2Name: "b", ConfigsAdded: 2, NewConfigs: []string{"x"}}
	if err := NewComparator("").SaveComparison(in, path); err != nil {
		t.Fatalf("SaveComparison: %v", err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temporary file left behind")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out ComparisonResult
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out.Report1Name != "a" || out.ConfigsAdded != 2 || len(out.NewConfigs) != 1 {
		t.Fatalf("read back %+v", out)
	}
}

func TestGenerateComparisonReportSections(t *testing.T) {
	c := NewComparator("")
	bare := c.GenerateComparisonReport(ComparisonResult{Report1Name: "a.json", Report2Name: "b.json"})
	if !strings.Contains(bare, "a.json vs b.json") || strings.Contains(bare, "## کانفیگ‌های جدید") {
		t.Fatalf("bare report = %q", bare)
	}
	full := c.GenerateComparisonReport(ComparisonResult{
		NewConfigs:       []string{"vless://new"},
		LostConfigs:      []string{"vless://lost"},
		ImprovedConfigs:  []ConfigChange{{Config: "up", OldRate: 10, NewRate: 60, Change: 50}},
		DeclinedConfigs:  []ConfigChange{{Config: "down", OldRate: 80, NewRate: 20, Change: -60}},
		SiteImprovements: map[string]SiteChange{"google": {OldRate: 1, NewRate: 2, Change: 1}},
		SiteDeclines:     map[string]SiteChange{"x": {OldRate: 2, NewRate: 1, Change: -1}},
	})
	for _, want := range []string{"`vless://new`", "`vless://lost`", "| `up` | 10.0% | 60.0% | +50.0% |", "| `down` | 80.0% | 20.0% | -60.0% |", "| google |", "| x |"} {
		if !strings.Contains(full, want) {
			t.Fatalf("report is missing %q:\n%s", want, full)
		}
	}
}
