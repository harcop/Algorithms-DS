package leetcode

// LeetCode #896 - Monotonic Array
//
// The array is monotonic when it never rises, or it never falls.
func isMonotonic(nums []int) bool {
	rising, falling := true, true
	for i := 1; i < len(nums); i++ {
		if nums[i] < nums[i-1] {
			rising = false
		}
		if nums[i] > nums[i-1] {
			falling = false
		}
	}
	return rising || falling
}
