package leetcode

import "testing"

func TestEquationsPossibleExamples(t *testing.T) {
	if equationsPossible([]string{"a==b", "b!=a"}) {
		t.Fatal("equationsPossible() = true, want false")
	}
	if !equationsPossible([]string{"b==a", "a==b"}) {
		t.Fatal("equationsPossible() = false, want true")
	}
	if !equationsPossible([]string{"a==b", "b==c", "a==c"}) {
		t.Fatal("equationsPossible() = false, want true")
	}
	if equationsPossible([]string{"a==b", "b!=c", "c==a"}) {
		t.Fatal("equationsPossible() = true, want false")
	}
}
