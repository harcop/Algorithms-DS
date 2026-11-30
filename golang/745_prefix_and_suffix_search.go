package leetcode

// LeetCode #745 - Prefix and Suffix Search
//
// Every prefix and suffix of a word is stored, and a later word keeps the larger index.
type WordFilter struct {
	index map[string]int
}

func NewWordFilter(words []string) *WordFilter {
	index := map[string]int{}
	for i, word := range words {
		for a := 0; a <= len(word); a++ {
			for b := 0; b <= len(word); b++ {
				index[word[:a]+"#"+word[len(word)-b:]] = i
			}
		}
	}
	return &WordFilter{index: index}
}

func (w *WordFilter) F(prefix, suffix string) int {
	if i, ok := w.index[prefix+"#"+suffix]; ok {
		return i
	}
	return -1
}
