package leetcode

// LeetCode #1049 - Last Stone Weight II
//
// The stones are split into two groups whose sums are as close as possible, and the leftover is their difference.
func lastStoneWeightII(stones []int) int {
	total := 0
	for _, stone := range stones {
		total += stone
	}
	target := total / 2
	can := make([]bool, target+1)
	can[0] = true
	for _, stone := range stones {
		for sum := target; sum >= stone; sum-- {
			can[sum] = can[sum] || can[sum-stone]
		}
	}
	for sum := target; sum >= 0; sum-- {
		if can[sum] {
			return total - 2*sum
		}
	}
	return total
}
