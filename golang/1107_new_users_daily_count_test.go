package leetcode

import (
	"strings"
	"testing"
)

func TestNewUsersDailyCountSQL(t *testing.T) {
	query := strings.ToLower(newUsersDailyCountSQL)
	for _, piece := range []string{"activity = 'login'", "min(activity_date)", "2019-06-30", "<= 90"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("newUsersDailyCountSQL = %q, want %q", newUsersDailyCountSQL, piece)
		}
	}
}
