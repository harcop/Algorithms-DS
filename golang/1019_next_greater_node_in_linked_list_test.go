package leetcode

import "testing"

func TestNextLargerNodesExamples(t *testing.T) {
	got := nextLargerNodes(greaterNodeList(2, 1, 5))
	if !sameInts(got, []int{5, 5, 0}) {
		t.Fatalf("nextLargerNodes() = %v, want [5 5 0]", got)
	}
	got = nextLargerNodes(greaterNodeList(2, 7, 4, 3, 5))
	if !sameInts(got, []int{7, 0, 5, 5, 0}) {
		t.Fatalf("nextLargerNodes() = %v, want [7 0 5 5 0]", got)
	}
}

func greaterNodeList(values ...int) *ListNode {
	var head, tail *ListNode
	for _, value := range values {
		node := &ListNode{Val: value}
		if head == nil {
			head = node
			tail = node
			continue
		}
		tail.Next = node
		tail = node
	}
	return head
}
