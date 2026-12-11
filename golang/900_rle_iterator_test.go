package leetcode

import "testing"

func TestRLEIteratorExample(t *testing.T) {
	it := NewRLEIterator([]int{3, 8, 0, 9, 2, 5})
	got := []int{it.Next(2), it.Next(1), it.Next(1), it.Next(2)}
	want := []int{8, 8, 5, -1}
	if !sameInts(got, want) {
		t.Fatalf("RLEIterator = %v, want %v", got, want)
	}
}
