package leetcode

import (
	"strings"
	"testing"
)

func TestProductSalesAnalysisIIISQL(t *testing.T) {
	query := strings.ToLower(productSalesAnalysisIIISQL)
	for _, piece := range []string{"first_year", "min(year)", "group by product_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("productSalesAnalysisIIISQL = %q, want %q", productSalesAnalysisIIISQL, piece)
		}
	}
}
