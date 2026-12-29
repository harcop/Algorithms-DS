package leetcode

// LeetCode #1201 - Ugly Number III
//
// A binary search finds the smallest value that has at least n multiples of a, b, or c below it.
func nthUglyNumberIII(n int, a int, b int, c int) int {
	lcmAB, lcmAC, lcmBC := lcmInt(a, b), lcmInt(a, c), lcmInt(b, c)
	lcmABC := lcmInt(lcmAB, c)
	low, high := 1, 2_000_000_000
	for low < high {
		mid := (low + high) / 2
		count := mid/a + mid/b + mid/c - mid/lcmAB - mid/lcmAC - mid/lcmBC + mid/lcmABC
		if count >= n {
			high = mid
			continue
		}
		low = mid + 1
	}
	return low
}

func lcmInt(a, b int) int {
	x, y := a, b
	for y != 0 {
		x, y = y, x%y
	}
	return a / x * b
}
