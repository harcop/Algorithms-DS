package leetcode

// LeetCode #921 - Minimum Add to Make Parentheses Valid
//
// A close without an open needs an inserted open, and leftover opens each need a close.
func minAddToMakeValid(s string) int {
	open, extra := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			open++
			continue
		}
		if open > 0 {
			open--
			continue
		}
		extra++
	}
	return extra + open
}
