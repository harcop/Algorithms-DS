package leetcode

import (
	"strings"
	"testing"
)

func TestGamePlayAnalysisVSQL(t *testing.T) {
	query := strings.ToLower(gamePlayAnalysisVSQL)
	for _, piece := range []string{"min(event_date)", "install_dt", "day1_retention", "interval 1 day"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("gamePlayAnalysisVSQL = %q, want %q", gamePlayAnalysisVSQL, piece)
		}
	}
}
