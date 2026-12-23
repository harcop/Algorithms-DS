package leetcode

import (
	"strings"
	"testing"
)

func TestSalesAnalysisIIISQL(t *testing.T) {
	query := strings.ToLower(salesAnalysisIIISQL)
	for _, piece := range []string{"min(sale_date)", "max(sale_date)", "2019-01-01", "2019-03-31"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("salesAnalysisIIISQL = %q, want %q", salesAnalysisIIISQL, piece)
		}
	}
}
