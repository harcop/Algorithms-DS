package leetcode

import (
	"strings"
	"testing"
)

func TestRunningTotalForDifferentGendersSQL(t *testing.T) {
	query := strings.ToLower(runningTotalForDifferentGendersSQL)
	for _, piece := range []string{"partition by gender", "order by gender, day", "as total"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("runningTotalForDifferentGendersSQL = %q, want %q", runningTotalForDifferentGendersSQL, piece)
		}
	}
}
