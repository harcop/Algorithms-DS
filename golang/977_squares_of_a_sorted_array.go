package leetcode

// LeetCode #977 - Squares of a Sorted Array
//
// The larger square is taken from whichever end is farther from zero.
func sortedSquares(nums []int) []int {
	squares := make([]int, len(nums))
	left, right := 0, len(nums)-1
	for index := len(nums) - 1; index >= 0; index-- {
		if absInt(nums[left]) > absInt(nums[right]) {
			squares[index] = nums[left] * nums[left]
			left++
			continue
		}
		squares[index] = nums[right] * nums[right]
		right--
	}
	return squares
}
