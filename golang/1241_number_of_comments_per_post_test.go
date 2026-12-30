package leetcode

import (
	"strings"
	"testing"
)

func TestNumberOfCommentsPerPostSQL(t *testing.T) {
	query := strings.ToLower(numberOfCommentsPerPostSQL)
	for _, piece := range []string{"count(distinct c.sub_id)", "parent_id is null", "order by post_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("numberOfCommentsPerPostSQL = %q, want %q", numberOfCommentsPerPostSQL, piece)
		}
	}
}
