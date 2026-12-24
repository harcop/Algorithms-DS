package leetcode

// LeetCode #1111 - Maximum Nesting Depth of Two Valid Parentheses Strings
//
// Parentheses at odd and even depths are split between the two groups, which halves the deepest nesting.
func maxDepthAfterSplit(seq string) []int {
	answer := make([]int, len(seq))
	depth := 0
	for i := 0; i < len(seq); i++ {
		if seq[i] == '(' {
			answer[i] = depth % 2
			depth++
			continue
		}
		depth--
		answer[i] = depth % 2
	}
	return answer
}
