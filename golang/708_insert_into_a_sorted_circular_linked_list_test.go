package leetcode

import "testing"

func TestInsertCircularExamples(t *testing.T) {
	n3 := &circularNode{Val: 3}
	n4 := &circularNode{Val: 4}
	n1 := &circularNode{Val: 1}
	n3.Next, n4.Next, n1.Next = n4, n1, n3
	if got := circularListValues(insertCircular(n3, 2)); !sameInts(got, []int{3, 4, 1, 2}) {
		t.Fatalf("insertCircular(2) = %v, want [3 4 1 2]", got)
	}

	only := insertCircular(nil, 1)
	if only.Val != 1 || only.Next != only {
		t.Fatal("insertCircular on an empty list did not make a single self-loop")
	}
}

func circularListValues(head *circularNode) []int {
	var values []int
	for cur := head; ; cur = cur.Next {
		values = append(values, cur.Val)
		if cur.Next == head {
			break
		}
	}
	return values
}
