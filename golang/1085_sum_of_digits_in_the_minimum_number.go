package leetcode

// LeetCode #1085 - Sum of Digits in the Minimum Number
//
// The smallest value is reduced to its digit sum, and the answer is 1 when that sum is even.
func sumOfDigits(nums []int) int {
	smallest := nums[0]
	for _, value := range nums[1:] {
		if value < smallest {
			smallest = value
		}
	}
	digitSum := 0
	for smallest > 0 {
		digitSum += smallest % 10
		smallest /= 10
	}
	if digitSum%2 == 0 {
		return 1
	}
	return 0
}
