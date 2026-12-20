package leetcode

// LeetCode #1031 - Maximum Sum of Two Non-Overlapping Subarrays
//
// One window stays to the left of the other, and the two lengths are tried in both orders.
func maxSumTwoNoOverlap(nums []int, firstLen int, secondLen int) int {
	return max(bestTwoWindows(nums, firstLen, secondLen), bestTwoWindows(nums, secondLen, firstLen))
}

func bestTwoWindows(nums []int, leftLen int, rightLen int) int {
	prefix := make([]int, len(nums)+1)
	for i, value := range nums {
		prefix[i+1] = prefix[i] + value
	}
	bestLeft, best := 0, 0
	for end := leftLen + rightLen; end <= len(nums); end++ {
		leftSum := prefix[end-rightLen] - prefix[end-rightLen-leftLen]
		bestLeft = max(bestLeft, leftSum)
		rightSum := prefix[end] - prefix[end-rightLen]
		best = max(best, bestLeft+rightSum)
	}
	return best
}
