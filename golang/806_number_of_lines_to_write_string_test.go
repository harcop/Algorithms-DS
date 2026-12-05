package leetcode

import "testing"

func TestNumberOfLinesExamples(t *testing.T) {
	widths := []int{10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10}
	got := numberOfLines(widths, "abcdefghijklmnopqrstuvwxyz")
	if !sameInts(got, []int{3, 60}) {
		t.Fatalf("numberOfLines() = %v, want [3 60]", got)
	}
	widths[0] = 4
	got = numberOfLines(widths, "bbbcccdddaaa")
	if !sameInts(got, []int{2, 4}) {
		t.Fatalf("numberOfLines() = %v, want [2 4]", got)
	}
}
