package leetcode

// LeetCode #912 - Sort an Array
//
// Merge sort orders each half, then merges those halves back together.
func sortArray(nums []int) []int {
	if len(nums) <= 1 {
		return append([]int(nil), nums...)
	}
	mid := len(nums) / 2
	left := sortArray(nums[:mid])
	right := sortArray(nums[mid:])
	merged := make([]int, 0, len(nums))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			merged = append(merged, left[i])
			i++
		} else {
			merged = append(merged, right[j])
			j++
		}
	}
	merged = append(merged, left[i:]...)
	merged = append(merged, right[j:]...)
	return merged
}
