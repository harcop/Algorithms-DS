package leetcode

import (
	"strings"
	"testing"
)

func TestActiveBusinessesSQL(t *testing.T) {
	query := strings.ToLower(activeBusinessesSQL)
	for _, piece := range []string{"avg(occurrences)", "having count(*) > 1", "group by business_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("activeBusinessesSQL = %q, want %q", activeBusinessesSQL, piece)
		}
	}
}
