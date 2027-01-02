package leetcode

// LeetCode #1313 - Decompress Run-Length Encoded List
//
// Each pair writes its value as many times as its frequency, and the pairs are expanded from left to right.
func decompressRLElist(nums []int) []int {
	answer := []int{}
	for i := 0; i < len(nums); i += 2 {
		for count := 0; count < nums[i]; count++ {
			answer = append(answer, nums[i+1])
		}
	}
	return answer
}
