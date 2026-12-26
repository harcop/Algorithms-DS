package leetcode

import (
	"strings"
	"testing"
)

func TestMarketAnalysisIISQL(t *testing.T) {
	query := strings.ToLower(marketAnalysisIISQL)
	for _, piece := range []string{"2nd_item_fav_brand", "sale_rank = 2", "favorite_brand"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("marketAnalysisIISQL = %q, want %q", marketAnalysisIISQL, piece)
		}
	}
}
