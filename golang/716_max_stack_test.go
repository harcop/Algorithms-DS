package leetcode

import "testing"

func TestMaxStackExample(t *testing.T) {
	stack := NewMaxStack()
	stack.Push(5)
	stack.Push(1)
	stack.Push(5)
	if got := stack.Top(); got != 5 {
		t.Fatalf("Top() = %d, want 5", got)
	}
	if got := stack.PopMax(); got != 5 {
		t.Fatalf("PopMax() = %d, want 5", got)
	}
	if got := stack.Top(); got != 1 {
		t.Fatalf("Top() = %d, want 1", got)
	}
	if got := stack.PeekMax(); got != 5 {
		t.Fatalf("PeekMax() = %d, want 5", got)
	}
	if got := stack.Pop(); got != 1 {
		t.Fatalf("Pop() = %d, want 1", got)
	}
	if got := stack.Top(); got != 5 {
		t.Fatalf("Top() = %d, want 5", got)
	}
}
