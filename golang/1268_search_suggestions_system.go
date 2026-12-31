package leetcode

import (
	"sort"
	"strings"
)

// LeetCode #1268 - Search Suggestions System
//
// Products are sorted once, and each typed prefix keeps the first three names that still start with that prefix.
func suggestedProducts(products []string, searchWord string) [][]string {
	sort.Strings(products)
	answer := make([][]string, len(searchWord))
	prefix := ""
	for i := 0; i < len(searchWord); i++ {
		prefix += string(searchWord[i])
		start := sort.Search(len(products), func(j int) bool { return products[j] >= prefix })
		suggestions := []string{}
		for j := start; j < len(products) && len(suggestions) < 3; j++ {
			if !strings.HasPrefix(products[j], prefix) {
				break
			}
			suggestions = append(suggestions, products[j])
		}
		answer[i] = suggestions
	}
	return answer
}
