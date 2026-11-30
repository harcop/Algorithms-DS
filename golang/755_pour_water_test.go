package leetcode

import "testing"

func TestPourWaterExamples(t *testing.T) {
	got := pourWater([]int{2, 1, 1, 2, 1, 2, 2}, 4, 3)
	want := []int{2, 2, 2, 3, 2, 2, 2}
	if !sameInts(got, want) {
		t.Fatalf("pourWater() = %v, want %v", got, want)
	}
	got = pourWater([]int{1, 2, 3, 4}, 2, 2)
	want = []int{2, 3, 3, 4}
	if !sameInts(got, want) {
		t.Fatalf("pourWater() = %v, want %v", got, want)
	}
	got = pourWater([]int{3, 1, 3}, 5, 1)
	want = []int{4, 4, 4}
	if !sameInts(got, want) {
		t.Fatalf("pourWater() = %v, want %v", got, want)
	}
}
