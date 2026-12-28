package leetcode

// LeetCode #1190 - Reverse Substrings Between Each Pair of Parentheses
//
// Each closing bracket reverses the letters collected since its matching opening bracket.
func reverseParentheses(s string) string {
	result := []byte{}
	starts := []int{}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			starts = append(starts, len(result))
		case ')':
			left := starts[len(starts)-1]
			starts = starts[:len(starts)-1]
			for right := len(result) - 1; left < right; left, right = left+1, right-1 {
				result[left], result[right] = result[right], result[left]
			}
		default:
			result = append(result, s[i])
		}
	}
	return string(result)
}
