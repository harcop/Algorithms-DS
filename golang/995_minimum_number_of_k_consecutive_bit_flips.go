package leetcode

// LeetCode #995 - Minimum Number of K Consecutive Bit Flips
//
// A bit that is still zero under the current flips must start a new flip, which ends k positions later.
func minKBitFlips(nums []int, k int) int {
	flipped := 0
	ends := make([]int, len(nums))
	flips := 0
	for i, bit := range nums {
		flipped ^= ends[i]
		if bit^flipped != 0 {
			continue
		}
		if i+k > len(nums) {
			return -1
		}
		flips++
		flipped ^= 1
		if i+k < len(nums) {
			ends[i+k] ^= 1
		}
	}
	return flips
}
