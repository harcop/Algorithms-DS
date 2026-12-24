package leetcode

import (
	"strings"
	"testing"
)

func TestHighestGradeForEachStudentSQL(t *testing.T) {
	query := strings.ToLower(highestGradeForEachStudentSQL)
	for _, piece := range []string{"max(grade)", "min(course_id)", "order by student_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("highestGradeForEachStudentSQL = %q, want %q", highestGradeForEachStudentSQL, piece)
		}
	}
}
