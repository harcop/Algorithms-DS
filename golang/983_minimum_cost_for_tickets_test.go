package leetcode

import "testing"

func TestMincostTicketsExamples(t *testing.T) {
	if got := mincostTickets([]int{1, 4, 6, 7, 8, 20}, []int{2, 7, 15}); got != 11 {
		t.Fatalf("mincostTickets() = %d, want 11", got)
	}
	if got := mincostTickets([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 30, 31}, []int{2, 7, 15}); got != 17 {
		t.Fatalf("mincostTickets() = %d, want 17", got)
	}
}
