package leetcode

// LeetCode #1081 - Smallest Subsequence of Distinct Characters
//
// A later letter can replace a larger unused letter that still appears again, which builds the smallest subsequence of every distinct character.
func smallestSubsequence(s string) string {
	var remaining [26]int
	for i := 0; i < len(s); i++ {
		remaining[s[i]-'a']++
	}
	var used [26]bool
	stack := make([]byte, 0, 26)
	for i := 0; i < len(s); i++ {
		letter := s[i]
		index := letter - 'a'
		remaining[index]--
		if used[index] {
			continue
		}
		for len(stack) > 0 && letter < stack[len(stack)-1] && remaining[stack[len(stack)-1]-'a'] > 0 {
			used[stack[len(stack)-1]-'a'] = false
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, letter)
		used[index] = true
	}
	return string(stack)
}
