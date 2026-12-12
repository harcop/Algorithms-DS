package leetcode

// LeetCode #905 - Sort Array By Parity
//
// Each even value is swapped into the next open spot at the front.
func sortArrayByParity(nums []int) []int {
	even := 0
	for i, value := range nums {
		if value%2 == 0 {
			nums[even], nums[i] = nums[i], nums[even]
			even++
		}
	}
	return nums
}
