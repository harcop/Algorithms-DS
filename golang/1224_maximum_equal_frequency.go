package leetcode

// LeetCode #1224 - Maximum Equal Frequency
//
// Each prefix is valid when one removal leaves every remaining value with the same occurrence count.
func maxEqualFreq(nums []int) int {
	freq := map[int]int{}
	count := map[int]int{}
	maxFreq, answer := 0, 0
	for i, value := range nums {
		if freq[value] > 0 {
			count[freq[value]]--
		}
		freq[value]++
		count[freq[value]]++
		if freq[value] > maxFreq {
			maxFreq = freq[value]
		}
		length := i + 1
		if maxFreq == 1 ||
			(count[maxFreq] == 1 && count[maxFreq]*maxFreq+count[maxFreq-1]*(maxFreq-1) == length) ||
			(count[1] == 1 && count[maxFreq]*maxFreq+1 == length) {
			answer = length
		}
	}
	return answer
}
