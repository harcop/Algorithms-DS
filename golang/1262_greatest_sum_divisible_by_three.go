package leetcode

// LeetCode #1262 - Greatest Sum Divisible by Three
//
// Each number updates the best sums for the three remainders, and the remainder-zero total is the answer.
func maxSumDivThree(nums []int) int {
	best := [3]int{0, -1 << 30, -1 << 30}
	for _, value := range nums {
		next := best
		for remainder := 0; remainder < 3; remainder++ {
			updated := (remainder + value%3) % 3
			if best[remainder]+value > next[updated] {
				next[updated] = best[remainder] + value
			}
		}
		best = next
	}
	return best[0]
}
