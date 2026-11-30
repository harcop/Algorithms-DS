package leetcode

// LeetCode #724 - Find Pivot Index
//
// The pivot is the index whose left-hand sum equals the total minus that sum and the value itself.
func pivotIndex(nums []int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	left := 0
	for i, num := range nums {
		if left == total-left-num {
			return i
		}
		left += num
	}
	return -1
}
