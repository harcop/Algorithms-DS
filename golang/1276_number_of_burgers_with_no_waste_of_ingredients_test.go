package leetcode

import "testing"

func TestNumOfBurgersExamples(t *testing.T) {
	if got := numOfBurgers(16, 7); !sameInts(got, []int{1, 6}) {
		t.Fatalf("numOfBurgers(16, 7) = %v, want [1 6]", got)
	}
	if got := numOfBurgers(17, 4); len(got) != 0 {
		t.Fatalf("numOfBurgers(17, 4) = %v, want none", got)
	}
	if got := numOfBurgers(4, 17); len(got) != 0 {
		t.Fatalf("numOfBurgers(4, 17) = %v, want none", got)
	}
}
