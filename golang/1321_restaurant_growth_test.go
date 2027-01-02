package leetcode

import (
	"strings"
	"testing"
)

func TestRestaurantGrowthSQL(t *testing.T) {
	query := strings.ToLower(restaurantGrowthSQL)
	for _, piece := range []string{"rows between 6 preceding and current row", "average_amount", "interval 6 day"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("restaurantGrowthSQL = %q, want %q", restaurantGrowthSQL, piece)
		}
	}
}
