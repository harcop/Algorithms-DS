package leetcode

import (
	"strings"
	"testing"
)

func TestProductPriceAtGivenDateSQL(t *testing.T) {
	query := strings.ToLower(productPriceAtGivenDateSQL)
	for _, piece := range []string{"change_date <= '2019-08-16'", "ifnull(latest.price, 10)", "max(change_date)"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("productPriceAtGivenDateSQL = %q, want %q", productPriceAtGivenDateSQL, piece)
		}
	}
}
