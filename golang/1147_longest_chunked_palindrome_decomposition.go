package leetcode

// LeetCode #1147 - Longest Chunked Palindrome Decomposition
//
// The shortest matching prefix and suffix are cut first, and a leftover middle counts as one chunk.
func longestDecomposition(text string) int {
	chunks := 0
	left, right := 0, len(text)-1
	for left <= right {
		matched := false
		for size := 1; left+size-1 < right-size+1; size++ {
			if text[left:left+size] == text[right-size+1:right+1] {
				chunks += 2
				left += size
				right -= size
				matched = true
				break
			}
		}
		if !matched {
			return chunks + 1
		}
	}
	return chunks
}
