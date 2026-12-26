package leetcode

import (
	"strings"
	"testing"
)

func TestUserActivityPast30DaysISQL(t *testing.T) {
	query := strings.ToLower(userActivityPast30DaysISQL)
	for _, piece := range []string{"count(distinct user_id)", "2019-06-28", "2019-07-27", "active_users"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("userActivityPast30DaysISQL = %q, want %q", userActivityPast30DaysISQL, piece)
		}
	}
}
