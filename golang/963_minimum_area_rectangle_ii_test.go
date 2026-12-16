package leetcode

import (
	"math"
	"testing"
)

func TestMinAreaFreeRectExamples(t *testing.T) {
	check := func(points [][]int, want float64) {
		got := minAreaFreeRect(points)
		if math.Abs(got-want) > 1e-5 {
			t.Fatalf("minAreaFreeRect() = %v, want %v", got, want)
		}
	}
	check([][]int{{1, 2}, {2, 1}, {1, 0}, {0, 1}}, 2)
	check([][]int{{0, 1}, {2, 1}, {1, 1}, {1, 0}, {2, 0}}, 1)
	check([][]int{{0, 3}, {1, 2}, {3, 1}, {1, 3}, {2, 1}}, 0)
}
