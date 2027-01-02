package leetcode

// LeetCode #1316 - Distinct Echo Substrings
//
// Every even-length window is checked for two equal halves, and each matching substring is stored once.
func distinctEchoSubstrings(text string) int {
	seen := map[string]bool{}
	n := len(text)
	for length := 1; length*2 <= n; length++ {
		for start := 0; start+2*length <= n; start++ {
			if text[start:start+length] == text[start+length:start+2*length] {
				seen[text[start:start+2*length]] = true
			}
		}
	}
	return len(seen)
}
