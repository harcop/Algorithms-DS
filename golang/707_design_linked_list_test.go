package leetcode

import "testing"

func TestMyLinkedListExample(t *testing.T) {
	list := NewMyLinkedList()
	list.AddAtHead(1)
	list.AddAtTail(3)
	list.AddAtIndex(1, 2)
	if got := list.Get(1); got != 2 {
		t.Fatalf("Get(1) = %d, want 2", got)
	}
	list.DeleteAtIndex(1)
	if got := list.Get(1); got != 3 {
		t.Fatalf("Get(1) after delete = %d, want 3", got)
	}
	if got := list.Get(3); got != -1 {
		t.Fatalf("Get(3) = %d, want -1", got)
	}
}
