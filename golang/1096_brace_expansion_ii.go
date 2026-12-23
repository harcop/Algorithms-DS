package leetcode

import "sort"

// LeetCode #1096 - Brace Expansion II
//
// Unions collect alternative words, concatenations multiply neighboring sets, and the distinct results are sorted.
func braceExpansionII(expression string) []string {
	index := 0
	words := parseBraceUnion(expression, &index)
	seen := map[string]bool{}
	unique := []string{}
	for _, word := range words {
		if seen[word] {
			continue
		}
		seen[word] = true
		unique = append(unique, word)
	}
	sort.Strings(unique)
	return unique
}

func parseBraceUnion(expression string, index *int) []string {
	words := parseBraceConcat(expression, index)
	for *index < len(expression) && expression[*index] == ',' {
		*index++
		words = append(words, parseBraceConcat(expression, index)...)
	}
	return words
}

func parseBraceConcat(expression string, index *int) []string {
	words := []string{""}
	for *index < len(expression) && expression[*index] != ',' && expression[*index] != '}' {
		factor := parseBraceFactor(expression, index)
		next := make([]string, 0, len(words)*len(factor))
		for _, left := range words {
			for _, right := range factor {
				next = append(next, left+right)
			}
		}
		words = next
	}
	return words
}

func parseBraceFactor(expression string, index *int) []string {
	if expression[*index] != '{' {
		letter := string(expression[*index])
		*index++
		return []string{letter}
	}
	*index++
	words := parseBraceUnion(expression, index)
	*index++
	return words
}
