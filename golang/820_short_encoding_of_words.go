package leetcode

// LeetCode #820 - Short Encoding of Words
//
// A word that is a suffix of a longer word shares that word's ending, so only the longer one needs a marker.
func minimumLengthEncoding(words []string) int {
	kept := map[string]struct{}{}
	for _, word := range words {
		kept[word] = struct{}{}
	}
	for word := range kept {
		for i := 1; i < len(word); i++ {
			delete(kept, word[i:])
		}
	}
	length := 0
	for word := range kept {
		length += len(word) + 1
	}
	return length
}
