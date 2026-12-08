package leetcode

// LeetCode #848 - Shifting Letters
//
// Each shift moves its own letter and every letter before it, so the totals are accumulated from the right.
func shiftingLetters(s string, shifts []int) string {
	out := []byte(s)
	total := 0
	for i := len(shifts) - 1; i >= 0; i-- {
		total = (total + shifts[i]) % 26
		out[i] = byte('a' + (int(out[i]-'a')+total)%26)
	}
	return string(out)
}
