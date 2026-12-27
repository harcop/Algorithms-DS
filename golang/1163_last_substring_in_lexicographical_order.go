package leetcode

// LeetCode #1163 - Last Substring in Lexicographical Order
//
// The last substring is the largest suffix, and two starts are compared until the better suffix remains.
func lastSubstring(s string) string {
	best, candidate, offset := 0, 1, 0
	for candidate+offset < len(s) {
		if s[best+offset] == s[candidate+offset] {
			offset++
			continue
		}
		if s[best+offset] < s[candidate+offset] {
			best += offset + 1
			offset = 0
			if best >= candidate {
				candidate = best + 1
			}
			continue
		}
		candidate += offset + 1
		offset = 0
	}
	return s[best:]
}
