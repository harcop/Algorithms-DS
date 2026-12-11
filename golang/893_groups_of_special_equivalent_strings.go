package leetcode

import "sort"

// LeetCode #893 - Groups of Special-Equivalent Strings
//
// Strings match when the letters in even positions are the same multiset and the odd positions are too.
func numSpecialEquivGroups(words []string) int {
	groups := map[string]bool{}
	for _, word := range words {
		groups[equivSignature(word)] = true
	}
	return len(groups)
}

func equivSignature(word string) string {
	even := make([]byte, 0, (len(word)+1)/2)
	odd := make([]byte, 0, len(word)/2)
	for i := 0; i < len(word); i++ {
		if i%2 == 0 {
			even = append(even, word[i])
		} else {
			odd = append(odd, word[i])
		}
	}
	sort.Slice(even, func(i, j int) bool { return even[i] < even[j] })
	sort.Slice(odd, func(i, j int) bool { return odd[i] < odd[j] })
	return string(even) + " " + string(odd)
}
