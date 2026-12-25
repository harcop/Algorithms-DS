package leetcode

// LeetCode #1133 - Largest Unique Number
//
// Frequencies are counted, and the largest value that appears once is returned.
func largestUniqueNumber(nums []int) int {
	count := [1001]int{}
	for _, value := range nums {
		count[value]++
	}
	for value := 1000; value >= 0; value-- {
		if count[value] == 1 {
			return value
		}
	}
	return -1
}
