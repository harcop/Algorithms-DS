package leetcode

import (
	"strings"
	"testing"
)

func TestFindTheStartAndEndNumberOfContinuousRangesSQL(t *testing.T) {
	query := strings.ToLower(findTheStartAndEndNumberOfContinuousRangesSQL)
	for _, piece := range []string{"row_number()", "start_id", "end_id", "order by start_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("findTheStartAndEndNumberOfContinuousRangesSQL = %q, want %q", findTheStartAndEndNumberOfContinuousRangesSQL, piece)
		}
	}
}
