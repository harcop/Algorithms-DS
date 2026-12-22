package leetcode

import (
	"strings"
	"testing"
)

func TestProjectEmployeesISQL(t *testing.T) {
	query := strings.ToLower(projectEmployeesISQL)
	for _, piece := range []string{"round(avg(experience_years), 2)", "average_years", "group by project_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("projectEmployeesISQL = %q, want %q", projectEmployeesISQL, piece)
		}
	}
}
