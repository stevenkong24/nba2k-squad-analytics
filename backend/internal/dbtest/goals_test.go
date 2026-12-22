package dbtest

import (
	"math"
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/analytics"
)

func TestGoalConstraints(t *testing.T) {
	t.Parallel()
	pool := New(t)
	squad, other := addSquad(t, pool, "A"), addSquad(t, pool, "B")
	const insert = "INSERT INTO squad_goals (squad_id, metric, direction, target) VALUES ($1, $2, $3, $4)"

	for _, bad := range [][]any{{"win_rate", "at_least", 1.0}, {"steals", "exactly", 1.0}, {"steals", "at_least", -1.0}, {"steals", "at_least", math.NaN()},
		{"steals", "at_least", math.Inf(1)}, {"fg_pct", "at_least", 45.0}, {"rebound_margin", "at_least", -301.0}} {
		rejects(t, pool, checkViolation, insert, append([]any{squad}, bad...)...)
	}
	exec(t, pool, insert, squad, "steals", "at_least", 5.0)
	rejects(t, pool, uniqueViolation, insert, squad, "steals", "at_least", 5.0)
	exec(t, pool, insert, other, "steals", "at_least", 5.0)
	exec(t, pool, "UPDATE squad_goals SET archived_at = now()")
	exec(t, pool, insert, squad, "steals", "at_least", 5.0)

	// The database accepts exactly the metrics and limits that the code does.
	known := 0
	for key := range analytics.TeamSummary(nil, 0).Metrics {
		if !analytics.GoalMetric(key) {
			rejects(t, pool, checkViolation, insert, squad, key, "at_most", 0.0)
			continue
		}
		known++
		low, high := analytics.GoalRange(key)
		exec(t, pool, insert, squad, key, "at_most", low)
		exec(t, pool, insert, squad, key, "at_most", high)
		rejects(t, pool, checkViolation, insert, squad, key, "at_most", low-0.1)
		rejects(t, pool, checkViolation, insert, squad, key, "at_most", high+0.1)
	}
	if known != 29 {
		t.Errorf("%d metrics can be goals", known)
	}
}
