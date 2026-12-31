package leetcode

import (
	"strings"
	"testing"
)

func TestPageRecommendationsSQL(t *testing.T) {
	query := strings.ToLower(pageRecommendationsSQL)
	for _, piece := range []string{"recommended_page", "user_id = 1", "not in"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("pageRecommendationsSQL = %q, want %q", pageRecommendationsSQL, piece)
		}
	}
}
