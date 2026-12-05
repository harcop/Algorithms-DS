package leetcode

// LeetCode #801 - Minimum Swaps To Make Sequences Increasing
//
// At each index the cheaper choice is to keep the pair or swap it, as long as both arrays stay increasing.
func minSwap(nums1 []int, nums2 []int) int {
	const far = 1 << 30
	keep, swapped := 0, 1
	for i := 1; i < len(nums1); i++ {
		nextKeep, nextSwap := far, far
		if nums1[i] > nums1[i-1] && nums2[i] > nums2[i-1] {
			nextKeep = keep
			nextSwap = swapped + 1
		}
		if nums1[i] > nums2[i-1] && nums2[i] > nums1[i-1] {
			nextKeep = min(nextKeep, swapped)
			nextSwap = min(nextSwap, keep+1)
		}
		keep, swapped = nextKeep, nextSwap
	}
	return min(keep, swapped)
}
