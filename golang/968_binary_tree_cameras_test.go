package leetcode

import "testing"

func TestMinCameraCoverExamples(t *testing.T) {
	root := makeTree(0, makeTree(0, makeTree(0, nil, nil), makeTree(0, nil, nil)), nil)
	if got := minCameraCover(root); got != 1 {
		t.Fatalf("minCameraCover() = %d, want 1", got)
	}
	root = makeTree(0,
		makeTree(0, makeTree(0, nil, makeTree(0, nil, nil)), nil),
		nil)
	if got := minCameraCover(root); got != 2 {
		t.Fatalf("minCameraCover() = %d, want 2", got)
	}
}
