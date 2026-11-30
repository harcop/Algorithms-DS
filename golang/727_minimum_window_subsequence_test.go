package leetcode

import "testing"

func TestMinWindowSubsequenceExamples(t *testing.T) {
	if got := minWindowSubsequence("abcdebdde", "bde"); got != "bcde" {
		t.Fatalf("minWindowSubsequence() = %q, want bcde", got)
	}
	if got := minWindowSubsequence("jmeqksfrsdcmsiwvaovztaqenprpvnbstl", "u"); got != "" {
		t.Fatalf("minWindowSubsequence() = %q, want empty", got)
	}
}
