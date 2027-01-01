package leetcode

import "testing"

func TestGetAllElementsExamples(t *testing.T) {
	root1 := makeTree(2, makeTree(1, nil, nil), makeTree(4, nil, nil))
	root2 := makeTree(1, makeTree(0, nil, nil), makeTree(3, nil, nil))
	if got := getAllElements(root1, root2); !sameInts(got, []int{0, 1, 1, 2, 3, 4}) {
		t.Fatalf("getAllElements() = %v, want [0 1 1 2 3 4]", got)
	}
	root1 = makeTree(1, nil, makeTree(8, nil, nil))
	root2 = makeTree(8, makeTree(1, nil, nil), nil)
	if got := getAllElements(root1, root2); !sameInts(got, []int{1, 1, 8, 8}) {
		t.Fatalf("getAllElements() = %v, want [1 1 8 8]", got)
	}
}
