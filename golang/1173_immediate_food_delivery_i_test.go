package leetcode

import (
	"strings"
	"testing"
)

func TestImmediateFoodDeliveryISQL(t *testing.T) {
	query := strings.ToLower(immediateFoodDeliveryISQL)
	for _, piece := range []string{"order_date = customer_pref_delivery_date", "round(", "immediate_percentage"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("immediateFoodDeliveryISQL = %q, want %q", immediateFoodDeliveryISQL, piece)
		}
	}
}
