package leetcode

import (
	"strings"
	"testing"
)

func TestReportContiguousDatesSQL(t *testing.T) {
	query := strings.ToLower(reportContiguousDatesSQL)
	for _, piece := range []string{"union all", "partition by period_state", "order by start_date"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("reportContiguousDatesSQL = %q, want %q", reportContiguousDatesSQL, piece)
		}
	}
}
