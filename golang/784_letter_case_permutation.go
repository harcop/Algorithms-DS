package leetcode

// LeetCode #784 - Letter Case Permutation
//
// Each letter can keep or switch its case, and digits stay as they are.
func letterCasePermutation(s string) []string {
	buf := []byte(s)
	var out []string
	var walk func(int)
	walk = func(i int) {
		if i == len(buf) {
			out = append(out, string(buf))
			return
		}
		walk(i + 1)
		if isLetter(buf[i]) {
			buf[i] ^= ' '
			walk(i + 1)
			buf[i] ^= ' '
		}
	}
	walk(0)
	return out
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
