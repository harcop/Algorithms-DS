package leetcode

import (
	"strings"
	"testing"
)

func TestProjectEmployeesIIISQL(t *testing.T) {
	query := strings.ToLower(projectEmployeesIIISQL)
	for _, piece := range []string{"max(e2.experience_years)", "group by p2.project_id", "p.employee_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("projectEmployeesIIISQL = %q, want %q", projectEmployeesIIISQL, piece)
		}
	}
}
