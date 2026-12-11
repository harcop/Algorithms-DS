package leetcode

import "testing"

func TestConstructFromPrePostExamples(t *testing.T) {
	got := constructFromPrePost([]int{1, 2, 4, 5, 3, 6, 7}, []int{4, 5, 2, 6, 7, 3, 1})
	want := makeTree(1,
		makeTree(2, makeTree(4, nil, nil), makeTree(5, nil, nil)),
		makeTree(3, makeTree(6, nil, nil), makeTree(7, nil, nil)))
	if !isSameTree(got, want) {
		t.Fatalf("constructFromPrePost() built a different tree")
	}
	got = constructFromPrePost([]int{1}, []int{1})
	want = makeTree(1, nil, nil)
	if !isSameTree(got, want) {
		t.Fatalf("constructFromPrePost() built a different tree")
	}
}
