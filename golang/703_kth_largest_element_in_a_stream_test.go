package leetcode

import "testing"

func TestKthLargestExample(t *testing.T) {
	stream := NewKthLargest(3, []int{4, 5, 8, 2})
	want := []int{4, 5, 5, 8, 8}
	for i, value := range []int{3, 5, 10, 9, 4} {
		if got := stream.Add(value); got != want[i] {
			t.Fatalf("Add(%d) = %d, want %d", value, got, want[i])
		}
	}
}
