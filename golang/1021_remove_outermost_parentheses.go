package leetcode

// LeetCode #1021 - Remove Outermost Parentheses
//
// The outer pair of each primitive piece is dropped, and every parenthesis nested inside it is kept.
func removeOuterParentheses(s string) string {
	kept := make([]byte, 0, len(s))
	depth := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			if depth > 0 {
				kept = append(kept, '(')
			}
			depth++
			continue
		}
		depth--
		if depth > 0 {
			kept = append(kept, ')')
		}
	}
	return string(kept)
}
