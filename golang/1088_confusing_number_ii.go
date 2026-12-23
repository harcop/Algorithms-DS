package leetcode

// LeetCode #1088 - Confusing Number II
//
// Numbers are built only from digits that survive a half turn, and a built number counts when its rotation is different.
func confusingNumberII(n int) int {
	count := 0
	digits := []int{0, 1, 6, 8, 9}
	var build func(int)
	build = func(current int) {
		if current > n {
			return
		}
		if current > 0 && confusingNumber(current) {
			count++
		}
		for _, digit := range digits {
			if current == 0 && digit == 0 {
				continue
			}
			next := current*10 + digit
			if next < current {
				continue
			}
			build(next)
		}
	}
	build(0)
	return count
}
