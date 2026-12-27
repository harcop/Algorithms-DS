package leetcode

import (
	"strings"
	"testing"
)

func TestImmediateFoodDeliveryIISQL(t *testing.T) {
	query := strings.ToLower(immediateFoodDeliveryIISQL)
	for _, piece := range []string{"min(order_date)", "order_date = customer_pref_delivery_date", "immediate_percentage"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("immediateFoodDeliveryIISQL = %q, want %q", immediateFoodDeliveryIISQL, piece)
		}
	}
}
