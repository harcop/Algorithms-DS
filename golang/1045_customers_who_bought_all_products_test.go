package leetcode

import (
	"strings"
	"testing"
)

func TestCustomersWhoBoughtAllSQL(t *testing.T) {
	query := strings.ToLower(customersWhoBoughtAllSQL)
	for _, piece := range []string{"group by customer_id", "count(distinct product_key)", "from product"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("customersWhoBoughtAllSQL = %q, want %q", customersWhoBoughtAllSQL, piece)
		}
	}
}
