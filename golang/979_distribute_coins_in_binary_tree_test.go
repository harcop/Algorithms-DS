package leetcode

import "testing"

func TestDistributeCoinsExamples(t *testing.T) {
	root := makeTree(3, makeTree(0, nil, nil), makeTree(0, nil, nil))
	if got := distributeCoins(root); got != 2 {
		t.Fatalf("distributeCoins() = %d, want 2", got)
	}
	root = makeTree(0, makeTree(3, nil, nil), makeTree(0, nil, nil))
	if got := distributeCoins(root); got != 3 {
		t.Fatalf("distributeCoins() = %d, want 3", got)
	}
}
