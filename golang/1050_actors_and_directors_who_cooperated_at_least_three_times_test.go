package leetcode

import (
	"strings"
	"testing"
)

func TestActorsDirectorsSQL(t *testing.T) {
	query := strings.ToLower(actorsDirectorsSQL)
	for _, piece := range []string{"group by actor_id, director_id", "having count(*) >= 3"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("actorsDirectorsSQL = %q, want %q", actorsDirectorsSQL, piece)
		}
	}
}
