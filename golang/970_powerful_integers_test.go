package leetcode

import (
	"sort"
	"testing"
)

func TestPowerfulIntegersExamples(t *testing.T) {
	check := func(x, y, bound int, want []int) {
		got := powerfulIntegers(x, y, bound)
		sort.Ints(got)
		sort.Ints(want)
		if !sameInts(got, want) {
			t.Fatalf("powerfulIntegers(%d, %d, %d) = %v, want %v", x, y, bound, got, want)
		}
	}
	check(2, 3, 10, []int{2, 3, 4, 5, 7, 9, 10})
	check(3, 5, 15, []int{2, 4, 6, 8, 10, 14})
}
