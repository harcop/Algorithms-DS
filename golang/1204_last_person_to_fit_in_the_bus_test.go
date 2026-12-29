package leetcode

import (
	"strings"
	"testing"
)

func TestLastPersonToFitInTheBusSQL(t *testing.T) {
	query := strings.ToLower(lastPersonToFitInTheBusSQL)
	for _, piece := range []string{"sum(weight) over (order by turn)", "total <= 1000", "limit 1"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("lastPersonToFitInTheBusSQL = %q, want %q", lastPersonToFitInTheBusSQL, piece)
		}
	}
}
