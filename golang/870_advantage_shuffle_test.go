package leetcode

import "testing"

func TestAdvantageCountExamples(t *testing.T) {
	got := advantageCount([]int{2, 7, 11, 15}, []int{1, 10, 4, 11})
	want := []int{2, 11, 7, 15}
	if !sameInts(got, want) {
		t.Fatalf("advantageCount() = %v, want %v", got, want)
	}
	got = advantageCount([]int{12, 24, 8, 32}, []int{13, 25, 32, 11})
	want = []int{24, 32, 8, 12}
	if !sameInts(got, want) {
		t.Fatalf("advantageCount() = %v, want %v", got, want)
	}
}
