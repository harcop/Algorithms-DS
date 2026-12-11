package leetcode

// LeetCode #888 - Fair Candy Swap
//
// One box from Alice must be exchanged for the Bob box that closes half the difference in their totals.
func fairCandySwap(aliceSizes []int, bobSizes []int) []int {
	alice, bob := 0, 0
	owned := map[int]bool{}
	for _, size := range aliceSizes {
		alice += size
	}
	for _, size := range bobSizes {
		bob += size
		owned[size] = true
	}
	delta := (bob - alice) / 2
	for _, size := range aliceSizes {
		if owned[size+delta] {
			return []int{size, size + delta}
		}
	}
	return nil
}
