package leetcode

import (
	"strings"
	"testing"
)

func TestMonthlyTransactionsISQL(t *testing.T) {
	query := strings.ToLower(monthlyTransactionsISQL)
	for _, piece := range []string{"date_format(trans_date, '%y-%m')", "approved_total_amount", "group by month, country"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("monthlyTransactionsISQL = %q, want %q", monthlyTransactionsISQL, piece)
		}
	}
}
