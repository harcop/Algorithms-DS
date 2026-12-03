package leetcode

// LeetCode #771 - Jewels and Stones
//
// Every stone whose type appears in the jewel list counts.
func numJewelsInStones(jewels string, stones string) int {
	var jewel [128]bool
	for i := 0; i < len(jewels); i++ {
		jewel[jewels[i]] = true
	}
	count := 0
	for i := 0; i < len(stones); i++ {
		if jewel[stones[i]] {
			count++
		}
	}
	return count
}
