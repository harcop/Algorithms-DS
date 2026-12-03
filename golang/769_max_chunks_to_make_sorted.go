package leetcode

// LeetCode #769 - Max Chunks To Make Sorted
//
// A chunk of a permutation ends at the index where the largest value so far catches up to it.
func maxChunksToSorted(arr []int) int {
	chunks, hi := 0, 0
	for i, value := range arr {
		hi = max(hi, value)
		if hi == i {
			chunks++
		}
	}
	return chunks
}
