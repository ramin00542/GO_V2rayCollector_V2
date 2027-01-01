package domain

import "testing"

// The 8-hour cadence trades run count for depth: the defaults must match
// config/collector.json so an unset value cannot quietly shrink a run
// back to the old private-minutes budgets.
func TestQualityDefaultsMatchDeepRunBudgets(t *testing.T) {
	q := QualitySettings{}.WithDefaults()
	checks := map[string][2]int{
		"tester.budget_seconds":      {q.Tester.BudgetSeconds, 600},
		"tester.max_tests_per_run":   {q.Tester.MaxTestsPerRun, 3000},
		"tester.working_max_age_hrs": {q.Tester.WorkingMaxAgeHr, 24},
		"geoip.max_batches_per_run":  {q.GeoIP.MaxBatchesPerRun, 16},
		"clean_ip.max_checks":        {q.CleanIP.MaxChecks, 900},
		"exit_ip.max_per_run":        {q.ExitIP.MaxPerRun, 1400},
		"ai_check.max_per_run":       {q.AICheck.MaxPerRun, 180},
		"ai_check.budget_seconds":    {q.AICheck.BudgetSeconds, 150},
		"total_budget_seconds":       {q.TotalBudgetSeconds, 900},
	}
	for name, pair := range checks {
		if pair[0] != pair[1] {
			t.Errorf("%s default = %d, want %d", name, pair[0], pair[1])
		}
	}
}
