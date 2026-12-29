package leetcode

// LeetCode #1218 - Longest Arithmetic Subsequence of Given Difference
//
// Each value extends the best subsequence that ended at the value one difference below it.
func longestSubsequence(arr []int, difference int) int {
	best := map[int]int{}
	answer := 0
	for _, value := range arr {
		best[value] = best[value-difference] + 1
		answer = max(answer, best[value])
	}
	return answer
}
