package leetcode

import "testing"

func validCircularPermutation(got []int, n int, start int) bool {
	size := 1 << n
	if len(got) != size || got[0] != start {
		return false
	}
	seen := map[int]bool{}
	for i, value := range got {
		if value < 0 || value >= size || seen[value] {
			return false
		}
		seen[value] = true
		next := got[(i+1)%size]
		diff := value ^ next
		if diff == 0 || diff&(diff-1) != 0 {
			return false
		}
	}
	return true
}

func TestCircularPermutationExamples(t *testing.T) {
	if got := circularPermutation(2, 3); !validCircularPermutation(got, 2, 3) {
		t.Fatalf("circularPermutation(2, 3) = %v", got)
	}
	if got := circularPermutation(3, 2); !validCircularPermutation(got, 3, 2) {
		t.Fatalf("circularPermutation(3, 2) = %v", got)
	}
}
