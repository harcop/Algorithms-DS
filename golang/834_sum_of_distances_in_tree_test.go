package leetcode

import "testing"

func TestSumOfDistancesInTreeExample(t *testing.T) {
	edges := [][]int{{0, 1}, {0, 2}, {2, 3}, {2, 4}, {2, 5}}
	got := sumOfDistancesInTree(6, edges)
	want := []int{8, 12, 6, 10, 10, 10}
	if !sameInts(got, want) {
		t.Fatalf("sumOfDistancesInTree() = %v, want %v", got, want)
	}
}
