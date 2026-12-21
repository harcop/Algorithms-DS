package leetcode

import "testing"

func TestPrevPermOpt1Examples(t *testing.T) {
	if got := prevPermOpt1([]int{3, 2, 1}); !sameInts(got, []int{3, 1, 2}) {
		t.Fatalf("prevPermOpt1() = %v, want [3 1 2]", got)
	}
	if got := prevPermOpt1([]int{1, 1, 5}); !sameInts(got, []int{1, 1, 5}) {
		t.Fatalf("prevPermOpt1() = %v, want [1 1 5]", got)
	}
	if got := prevPermOpt1([]int{1, 9, 4, 6, 7}); !sameInts(got, []int{1, 7, 4, 6, 9}) {
		t.Fatalf("prevPermOpt1() = %v, want [1 7 4 6 9]", got)
	}
	if got := prevPermOpt1([]int{3, 1, 1, 3}); !sameInts(got, []int{1, 3, 1, 3}) {
		t.Fatalf("prevPermOpt1() = %v, want [1 3 1 3]", got)
	}
}
