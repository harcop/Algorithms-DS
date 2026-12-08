package leetcode

import "testing"

func TestLemonadeChangeExamples(t *testing.T) {
	if !lemonadeChange([]int{5, 5, 5, 10, 20}) {
		t.Fatalf("lemonadeChange() = false, want true")
	}
	if lemonadeChange([]int{5, 5, 10, 10, 20}) {
		t.Fatalf("lemonadeChange() = true, want false")
	}
}
