package leetcode

// LeetCode #922 - Sort Array By Parity II
//
// An odd value on an even index is swapped with the next even value sitting on an odd index.
func sortArrayByParityII(nums []int) []int {
	even, odd := 0, 1
	for even < len(nums) {
		if nums[even]%2 == 0 {
			even += 2
			continue
		}
		nums[even], nums[odd] = nums[odd], nums[even]
		odd += 2
	}
	return nums
}
