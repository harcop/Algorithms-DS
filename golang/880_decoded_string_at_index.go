package leetcode

// LeetCode #880 - Decoded String at Index
//
// The decoded length is shrunk from the right until the requested position lands on a letter.
func decodeAtIndex(s string, k int) string {
	size := int64(0)
	for i := 0; i < len(s); i++ {
		if s[i] >= '2' && s[i] <= '9' {
			size *= int64(s[i] - '0')
		} else {
			size++
		}
	}
	target := int64(k)
	for i := len(s) - 1; i >= 0; i-- {
		target %= size
		if target == 0 && s[i] >= 'a' && s[i] <= 'z' {
			return s[i : i+1]
		}
		if s[i] >= '2' && s[i] <= '9' {
			size /= int64(s[i] - '0')
		} else {
			size--
		}
	}
	return ""
}
