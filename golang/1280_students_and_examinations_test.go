package leetcode

import (
	"strings"
	"testing"
)

func TestStudentsAndExaminationsSQL(t *testing.T) {
	query := strings.ToLower(studentsAndExaminationsSQL)
	for _, piece := range []string{"join subjects", "attended_exams", "order by student_id, subject_name"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("studentsAndExaminationsSQL = %q, want %q", studentsAndExaminationsSQL, piece)
		}
	}
}
