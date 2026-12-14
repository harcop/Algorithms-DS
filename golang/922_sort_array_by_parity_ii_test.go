package leetcode

import "testing"

func TestSortArrayByParityIIExamples(t *testing.T) {
	got := sortArrayByParityII([]int{4, 2, 5, 7})
	if !parityMatchesIndex(got) {
		t.Fatalf("sortArrayByParityII() = %v, want even indexes even", got)
	}
	got = sortArrayByParityII([]int{2, 3})
	if !sameInts(got, []int{2, 3}) {
		t.Fatalf("sortArrayByParityII() = %v, want [2 3]", got)
	}
}

func parityMatchesIndex(nums []int) bool {
	for i, value := range nums {
		if value%2 != i%2 {
			return false
		}
	}
	return true
}
