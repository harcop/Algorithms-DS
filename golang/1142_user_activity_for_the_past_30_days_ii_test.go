package leetcode

import (
	"strings"
	"testing"
)

func TestUserActivityPast30DaysIISQL(t *testing.T) {
	query := strings.ToLower(userActivityPast30DaysIISQL)
	for _, piece := range []string{"count(distinct session_id)", "average_sessions_per_user", "2019-07-27", "round(avg(sessions), 2)"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("userActivityPast30DaysIISQL = %q, want %q", userActivityPast30DaysIISQL, piece)
		}
	}
}
