package leetcode

import (
	"strings"
	"testing"
)

func TestMonthlyTransactionsIISQL(t *testing.T) {
	query := strings.ToLower(monthlyTransactionsIISQL)
	for _, piece := range []string{"join chargebacks", "'chargeback'", "chargeback_amount", "having approved_count > 0"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("monthlyTransactionsIISQL = %q, want %q", monthlyTransactionsIISQL, piece)
		}
	}
}
