package leetcode

import "testing"

func TestEvaluateExamples(t *testing.T) {
	if got := evaluate("(add 1 2)"); got != 3 {
		t.Fatalf("evaluate(add 1 2) = %d, want 3", got)
	}
	if got := evaluate("(mult 3 (add 2 3))"); got != 15 {
		t.Fatalf("evaluate(mult) = %d, want 15", got)
	}
	if got := evaluate("(let x 2 (mult x (let x 3 x 4)))"); got != 8 {
		t.Fatalf("evaluate(let) = %d, want 8", got)
	}
	if got := evaluate("(let x 2 (add (let x 3 (let x 4 x)) x))"); got != 6 {
		t.Fatalf("evaluate(nested let) = %d, want 6", got)
	}
}
