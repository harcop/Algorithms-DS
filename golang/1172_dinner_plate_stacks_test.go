package leetcode

import "testing"

func TestDinnerPlatesExample(t *testing.T) {
	plates := NewDinnerPlates(2)
	plates.Push(1)
	plates.Push(2)
	plates.Push(3)
	plates.Push(4)
	plates.Push(5)
	if got := plates.PopAtStack(0); got != 2 {
		t.Fatalf("PopAtStack(0) = %d, want 2", got)
	}
	plates.Push(20)
	plates.Push(21)
	if got := plates.PopAtStack(0); got != 20 {
		t.Fatalf("PopAtStack(0) = %d, want 20", got)
	}
	if got := plates.PopAtStack(2); got != 21 {
		t.Fatalf("PopAtStack(2) = %d, want 21", got)
	}
	want := []int{5, 4, 3, 1, -1}
	for _, value := range want {
		if got := plates.Pop(); got != value {
			t.Fatalf("Pop() = %d, want %d", got, value)
		}
	}
}
