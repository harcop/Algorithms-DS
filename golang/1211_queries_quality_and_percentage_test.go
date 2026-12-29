package leetcode

import (
	"strings"
	"testing"
)

func TestQueriesQualityAndPercentageSQL(t *testing.T) {
	query := strings.ToLower(queriesQualityAndPercentageSQL)
	for _, piece := range []string{"avg(rating / position)", "poor_query_percentage", "query_name is not null"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("queriesQualityAndPercentageSQL = %q, want %q", queriesQualityAndPercentageSQL, piece)
		}
	}
}
