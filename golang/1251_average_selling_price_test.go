package leetcode

import (
	"strings"
	"testing"
)

func TestAverageSellingPriceSQL(t *testing.T) {
	query := strings.ToLower(averageSellingPriceSQL)
	for _, piece := range []string{"left join unitssold", "average_price", "between start_date and end_date"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("averageSellingPriceSQL = %q, want %q", averageSellingPriceSQL, piece)
		}
	}
}
