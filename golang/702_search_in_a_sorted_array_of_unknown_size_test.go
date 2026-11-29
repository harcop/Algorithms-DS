package leetcode

import (
	"math"
	"testing"
)

type secretReader struct {
	nums []int
}

func (r secretReader) Get(index int) int {
	if index < 0 || index >= len(r.nums) {
		return math.MaxInt32
	}
	return r.nums[index]
}

func TestSearchUnknownSizeExamples(t *testing.T) {
	reader := secretReader{nums: []int{-1, 0, 3, 5, 9, 12}}
	if got := searchUnknownSize(reader, 9); got != 4 {
		t.Fatalf("searchUnknownSize(9) = %d, want 4", got)
	}
	if got := searchUnknownSize(reader, 2); got != -1 {
		t.Fatalf("searchUnknownSize(2) = %d, want -1", got)
	}
}
