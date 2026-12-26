package leetcode

import (
	"strings"
	"testing"
)

func TestMarketAnalysisISQL(t *testing.T) {
	query := strings.ToLower(marketAnalysisISQL)
	for _, piece := range []string{"orders_in_2019", "year(o.order_date) = 2019", "left join orders"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("marketAnalysisISQL = %q, want %q", marketAnalysisISQL, piece)
		}
	}
}
