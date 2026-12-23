package leetcode

import (
	"strings"
	"testing"
)

func TestSalesAnalysisISQL(t *testing.T) {
	query := strings.ToLower(salesAnalysisISQL)
	for _, piece := range []string{"group by seller_id", "sum(price)", ">= all"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("salesAnalysisISQL = %q, want %q", salesAnalysisISQL, piece)
		}
	}
}
