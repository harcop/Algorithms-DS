package leetcode

// LeetCode #1065 - Index Pairs of a String
//
// Every substring is checked against the word list, and a match records its inclusive start and end indices.
func indexPairs(text string, words []string) [][]int {
	lookup := map[string]bool{}
	for _, word := range words {
		lookup[word] = true
	}
	pairs := [][]int{}
	for i := 0; i < len(text); i++ {
		for j := i; j < len(text); j++ {
			if lookup[text[i:j+1]] {
				pairs = append(pairs, []int{i, j})
			}
		}
	}
	return pairs
}
