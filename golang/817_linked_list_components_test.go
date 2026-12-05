package leetcode

import "testing"

func TestNumComponentsExamples(t *testing.T) {
	if got := numComponents(componentList(0, 1, 2, 3), []int{0, 1, 3}); got != 2 {
		t.Fatalf("numComponents() = %d, want 2", got)
	}
	if got := numComponents(componentList(0, 1, 2, 3, 4), []int{0, 3, 1, 4}); got != 2 {
		t.Fatalf("numComponents() = %d, want 2", got)
	}
}

func componentList(values ...int) *ListNode {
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
