package leetcode

import (
	"strings"
	"testing"
)

func TestProductSalesAnalysisISQL(t *testing.T) {
	query := strings.ToLower(productSalesAnalysisISQL)
	for _, piece := range []string{"product_name", "join product", "s.year", "s.price"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("productSalesAnalysisISQL = %q, want %q", productSalesAnalysisISQL, piece)
		}
	}
}
