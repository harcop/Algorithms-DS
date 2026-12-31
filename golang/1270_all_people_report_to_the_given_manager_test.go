package leetcode

import (
	"strings"
	"testing"
)

func TestAllPeopleReportToTheGivenManagerSQL(t *testing.T) {
	query := strings.ToLower(allPeopleReportToTheGivenManagerSQL)
	for _, piece := range []string{"e3.manager_id = 1", "employee_id != 1", "join employees as e2"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("allPeopleReportToTheGivenManagerSQL = %q, want %q", allPeopleReportToTheGivenManagerSQL, piece)
		}
	}
}
