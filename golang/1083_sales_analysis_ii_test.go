package leetcode

import (
	"strings"
	"testing"
)

func TestSalesAnalysisIISQL(t *testing.T) {
	query := strings.ToLower(salesAnalysisIISQL)
	for _, piece := range []string{"group by buyer_id", "product_name = 's8'", "product_name = 'iphone'"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("salesAnalysisIISQL = %q, want %q", salesAnalysisIISQL, piece)
		}
	}
}
