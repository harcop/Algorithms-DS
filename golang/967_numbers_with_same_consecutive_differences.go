package leetcode

import "sort"

// LeetCode #967 - Numbers With Same Consecutive Differences
//
// Each digit extends the number by k in either direction, and a leading zero is never started.
func numsSameConsecDiff(n int, k int) []int {
	if n == 1 {
		return []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	}
	numbers := make([]int, 0)
	var build func(int, int)
	build = func(length, value int) {
		if length == n {
			numbers = append(numbers, value)
			return
		}
		last := value % 10
		if next := last + k; next <= 9 {
			build(length+1, value*10+next)
		}
		if k > 0 {
			if next := last - k; next >= 0 {
				build(length+1, value*10+next)
			}
		}
	}
	for digit := 1; digit <= 9; digit++ {
		build(1, digit)
	}
	sort.Ints(numbers)
	return numbers
}
