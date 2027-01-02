package leetcode

import (
	"strings"
	"testing"
)

func TestListTheProductsOrderedInAPeriodSQL(t *testing.T) {
	query := strings.ToLower(listTheProductsOrderedInAPeriodSQL)
	for _, piece := range []string{"2020-02-01", "2020-02-29", "having sum(o.unit) >= 100", "product_name"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("listTheProductsOrderedInAPeriodSQL = %q, want %q", listTheProductsOrderedInAPeriodSQL, piece)
		}
	}
}
