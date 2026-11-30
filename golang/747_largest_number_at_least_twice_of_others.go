package leetcode

// LeetCode #747 - Largest Number At Least Twice of Others
//
// The largest value has to be at least twice every other value.
func dominantIndex(nums []int) int {
	best := 0
	for i, num := range nums {
		if num > nums[best] {
			best = i
		}
	}
	for i, num := range nums {
		if i != best && nums[best] < num*2 {
			return -1
		}
	}
	return best
}
