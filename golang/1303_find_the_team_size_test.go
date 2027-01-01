package leetcode

import (
	"strings"
	"testing"
)

func TestFindTheTeamSizeSQL(t *testing.T) {
	query := strings.ToLower(findTheTeamSizeSQL)
	for _, piece := range []string{"team_size", "count(*)", "group by team_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("findTheTeamSizeSQL = %q, want %q", findTheTeamSizeSQL, piece)
		}
	}
}
