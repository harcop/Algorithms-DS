package leetcode

import (
	"strings"
	"testing"
)

func TestProjectEmployeesIISQL(t *testing.T) {
	query := strings.ToLower(projectEmployeesIISQL)
	for _, piece := range []string{"group by project_id", "having count(*)", ">= all"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("projectEmployeesIISQL = %q, want %q", projectEmployeesIISQL, piece)
		}
	}
}
