package leetcode

import "testing"

func TestSplitListToPartsExamples(t *testing.T) {
	parts := splitListToParts(linkedFrom([]int{1, 2, 3}), 5)
	want := [][]int{{1}, {2}, {3}, nil, nil}
	if len(parts) != len(want) {
		t.Fatalf("splitListToParts() has %d parts, want %d", len(parts), len(want))
	}
	for i := range want {
		if got := linkedInts(parts[i]); !sameInts(got, want[i]) {
			t.Fatalf("part %d = %v, want %v", i, got, want[i])
		}
	}

	parts = splitListToParts(linkedFrom([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}), 3)
	want = [][]int{{1, 2, 3, 4}, {5, 6, 7}, {8, 9, 10}}
	for i := range want {
		if got := linkedInts(parts[i]); !sameInts(got, want[i]) {
			t.Fatalf("part %d = %v, want %v", i, got, want[i])
		}
	}
}

func linkedFrom(values []int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for _, value := range values {
		tail.Next = &ListNode{Val: value}
		tail = tail.Next
	}
	return dummy.Next
}

func linkedInts(head *ListNode) []int {
	var out []int
	for head != nil {
		out = append(out, head.Val)
		head = head.Next
	}
	return out
}
