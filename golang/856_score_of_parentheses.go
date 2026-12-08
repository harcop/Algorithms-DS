package leetcode

// LeetCode #856 - Score of Parentheses
//
// A matching pair doubles for every pair wrapped around it.
func scoreOfParentheses(s string) int {
	score, depth := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			depth++
			continue
		}
		depth--
		if s[i-1] == '(' {
			score += 1 << depth
		}
	}
	return score
}
