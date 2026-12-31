package leetcode

import "testing"

func TestFindElementsExamples(t *testing.T) {
	found := NewFindElements(makeTree(-1, nil, makeTree(-1, nil, nil)))
	if found.Find(1) || !found.Find(2) {
		t.Fatal("FindElements first example failed")
	}
	found = NewFindElements(makeTree(-1, makeTree(-1, makeTree(-1, nil, nil), makeTree(-1, nil, nil)), makeTree(-1, nil, nil)))
	if !found.Find(1) || !found.Find(3) || found.Find(5) {
		t.Fatal("FindElements second example failed")
	}
	found = NewFindElements(makeTree(-1, nil, makeTree(-1, makeTree(-1, nil, makeTree(-1, nil, nil)), nil)))
	if !found.Find(2) || found.Find(3) || found.Find(4) || !found.Find(5) {
		t.Fatal("FindElements third example failed")
	}
}
