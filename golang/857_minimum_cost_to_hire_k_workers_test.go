package leetcode

import (
	"math"
	"testing"
)

func TestMincostToHireWorkersExamples(t *testing.T) {
	got := mincostToHireWorkers([]int{10, 20, 5}, []int{70, 50, 30}, 2)
	if math.Abs(got-105) > 1e-5 {
		t.Fatalf("mincostToHireWorkers() = %v, want 105", got)
	}
	got = mincostToHireWorkers([]int{3, 1, 10, 10, 1}, []int{4, 8, 2, 2, 7}, 3)
	if math.Abs(got-30.66667) > 1e-5 {
		t.Fatalf("mincostToHireWorkers() = %v, want 30.66667", got)
	}
}
