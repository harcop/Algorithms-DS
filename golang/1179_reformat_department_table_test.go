package leetcode

import (
	"strings"
	"testing"
)

func TestReformatDepartmentTableSQL(t *testing.T) {
	query := strings.ToLower(reformatDepartmentTableSQL)
	for _, piece := range []string{"jan_revenue", "dec_revenue", "group by id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("reformatDepartmentTableSQL = %q, want %q", reformatDepartmentTableSQL, piece)
		}
	}
}
