package leetcode

// LeetCode #1003 - Check If Word Is Valid After Substitutions
//
// Removing every completed abc as soon as it appears leaves nothing when the word can be built from those insertions.
func isValidAbc(s string) bool {
	stack := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		stack = append(stack, s[i])
		if n := len(stack); n >= 3 && stack[n-3] == 'a' && stack[n-2] == 'b' && stack[n-1] == 'c' {
			stack = stack[:n-3]
		}
	}
	return len(stack) == 0
}
