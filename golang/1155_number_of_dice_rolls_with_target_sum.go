package leetcode

// LeetCode #1155 - Number of Dice Rolls With Target Sum
//
// Each extra die adds one face from 1 to k onto every reachable sum of the previous dice.
func numRollsToTarget(n int, k int, target int) int {
	const mod = 1_000_000_007
	ways := make([]int, target+1)
	ways[0] = 1
	for dice := 1; dice <= n; dice++ {
		next := make([]int, target+1)
		limit := dice * k
		if target < limit {
			limit = target
		}
		for sum := 1; sum <= limit; sum++ {
			faces := k
			if sum < faces {
				faces = sum
			}
			for face := 1; face <= faces; face++ {
				next[sum] = (next[sum] + ways[sum-face]) % mod
			}
		}
		ways = next
	}
	return ways[target]
}
