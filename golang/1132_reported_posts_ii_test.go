package leetcode

import (
	"strings"
	"testing"
)

func TestReportedPostsIISQL(t *testing.T) {
	query := strings.ToLower(reportedPostsIISQL)
	for _, piece := range []string{"extra = 'spam'", "round(avg(percent), 2)", "average_daily_percent"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("reportedPostsIISQL = %q, want %q", reportedPostsIISQL, piece)
		}
	}
}
