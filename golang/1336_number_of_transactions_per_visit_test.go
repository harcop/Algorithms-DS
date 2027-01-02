package leetcode

import (
	"strings"
	"testing"
)

func TestNumberOfTransactionsPerVisitSQL(t *testing.T) {
	query := strings.ToLower(numberOfTransactionsPerVisitSQL)
	for _, piece := range []string{"left join transactions", "transactions_count", "visits_count", "order by c.transactions_count"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("numberOfTransactionsPerVisitSQL = %q, want %q", numberOfTransactionsPerVisitSQL, piece)
		}
	}
}
