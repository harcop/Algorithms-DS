package leetcode

// LeetCode #1023 - Camelcase Matching
//
// Pattern letters must appear in order, and any uppercase letter that the pattern did not ask for rejects the query.
func camelMatch(queries []string, pattern string) []bool {
	answer := make([]bool, len(queries))
	for i, query := range queries {
		answer[i] = matchesCamel(query, pattern)
	}
	return answer
}

func matchesCamel(query string, pattern string) bool {
	matched := 0
	for i := 0; i < len(query); i++ {
		if matched < len(pattern) && query[i] == pattern[matched] {
			matched++
			continue
		}
		if query[i] >= 'A' && query[i] <= 'Z' {
			return false
		}
	}
	return matched == len(pattern)
}
