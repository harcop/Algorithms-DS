package leetcode

// LeetCode #709 - To Lower Case
//
// An uppercase letter drops by the gap between A and a, and every other byte stays put.
func toLowerCase(s string) string {
	out := []byte(s)
	for i, char := range out {
		if char >= 'A' && char <= 'Z' {
			out[i] = char - 'A' + 'a'
		}
	}
	return string(out)
}
