package leetcode

import "testing"

func TestRemoveOuterParenthesesExamples(t *testing.T) {
	if got := removeOuterParentheses("(()())(())"); got != "()()()" {
		t.Fatalf("removeOuterParentheses() = %q, want ()()()", got)
	}
	if got := removeOuterParentheses("(()())(())(()(()))"); got != "()()()()(())" {
		t.Fatalf("removeOuterParentheses() = %q, want ()()()()(())", got)
	}
	if got := removeOuterParentheses("()()"); got != "" {
		t.Fatalf("removeOuterParentheses() = %q, want empty", got)
	}
}
