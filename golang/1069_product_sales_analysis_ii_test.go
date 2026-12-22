package leetcode

import (
	"strings"
	"testing"
)

func TestProductSalesAnalysisIISQL(t *testing.T) {
	query := strings.ToLower(productSalesAnalysisIISQL)
	for _, piece := range []string{"sum(quantity)", "total_quantity", "group by product_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("productSalesAnalysisIISQL = %q, want %q", productSalesAnalysisIISQL, piece)
		}
	}
}
