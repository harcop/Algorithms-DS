package leetcode

import "testing"

func TestMaxLevelSumExamples(t *testing.T) {
	first := makeTree(1, makeTree(7, makeTree(7, nil, nil), makeTree(-8, nil, nil)), makeTree(0, nil, nil))
	if got := maxLevelSum(first); got != 2 {
		t.Fatalf("maxLevelSum() = %d, want 2", got)
	}
	second := makeTree(989, nil, makeTree(10250, makeTree(98693, nil, nil), makeTree(-89388, nil, makeTree(-32127, nil, nil))))
	if got := maxLevelSum(second); got != 2 {
		t.Fatalf("maxLevelSum() = %d, want 2", got)
	}
}
