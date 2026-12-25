package leetcode

import (
	"strings"
	"testing"
)

func TestUserPurchasePlatformSQL(t *testing.T) {
	query := strings.ToLower(userPurchasePlatformSQL)
	for _, piece := range []string{"'desktop'", "'mobile'", "'both'", "total_amount", "total_users"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("userPurchasePlatformSQL = %q, want %q", userPurchasePlatformSQL, piece)
		}
	}
}
