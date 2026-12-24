package leetcode

import (
	"strings"
	"testing"
)

func TestReportedPostsSQL(t *testing.T) {
	query := strings.ToLower(reportedPostsSQL)
	for _, piece := range []string{"count(distinct post_id)", "2019-07-04", "action = 'report'"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("reportedPostsSQL = %q, want %q", reportedPostsSQL, piece)
		}
	}
}
