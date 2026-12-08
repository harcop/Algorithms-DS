package leetcode

import "testing"

func TestScoreOfParenthesesExamples(t *testing.T) {
	if got := scoreOfParentheses("()"); got != 1 {
		t.Fatalf("scoreOfParentheses() = %d, want 1", got)
	}
	if got := scoreOfParentheses("(())"); got != 2 {
		t.Fatalf("scoreOfParentheses() = %d, want 2", got)
	}
	if got := scoreOfParentheses("()()"); got != 2 {
		t.Fatalf("scoreOfParentheses() = %d, want 2", got)
	}
	if got := scoreOfParentheses("(()(()))"); got != 6 {
		t.Fatalf("scoreOfParentheses() = %d, want 6", got)
	}
}
