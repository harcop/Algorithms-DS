package leetcode

import "strings"

// LeetCode #791 - Custom Sort String
//
// Letters are written in the given order, and any letter missing from that order follows them.
func customSortString(order string, s string) string {
	var count [26]int
	for i := 0; i < len(s); i++ {
		count[s[i]-'a']++
	}
	var b strings.Builder
	used := [26]bool{}
	for i := 0; i < len(order); i++ {
		c := order[i] - 'a'
		used[c] = true
		for count[c] > 0 {
			b.WriteByte(order[i])
			count[c]--
		}
	}
	for c := 0; c < 26; c++ {
		if used[c] {
			continue
		}
		for count[c] > 0 {
			b.WriteByte(byte('a' + c))
			count[c]--
		}
	}
	return b.String()
}
