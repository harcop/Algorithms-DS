package leetcode

import "testing"

func TestSumZeroExamples(t *testing.T) {
	if got := sumZero(5); !validZeroSum(got, 5) {
		t.Fatalf("sumZero(5) = %v, want 5 unique values that sum to 0", got)
	}
	if got := sumZero(3); !validZeroSum(got, 3) {
		t.Fatalf("sumZero(3) = %v, want 3 unique values that sum to 0", got)
	}
	if got := sumZero(1); !validZeroSum(got, 1) {
		t.Fatalf("sumZero(1) = %v, want [0]", got)
	}
}

func validZeroSum(values []int, n int) bool {
	if len(values) != n {
		return false
	}
	seen := map[int]bool{}
	sum := 0
	for _, value := range values {
		if seen[value] {
			return false
		}
		seen[value] = true
		sum += value
	}
	return sum == 0
}
