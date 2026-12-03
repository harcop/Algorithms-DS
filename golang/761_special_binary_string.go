package leetcode

import "sort"

// LeetCode #761 - Special Binary String
//
// Each special piece is sorted after its inside is, and the larger pieces come first.
func makeLargestSpecial(s string) string {
	var parts []string
	balance, start := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == '1' {
			balance++
		} else {
			balance--
		}
		if balance == 0 {
			inner := makeLargestSpecial(s[start+1 : i])
			parts = append(parts, "1"+inner+"0")
			start = i + 1
		}
	}
	sort.Slice(parts, func(i, j int) bool {
		return parts[i] > parts[j]
	})
	out := ""
	for _, part := range parts {
		out += part
	}
	return out
}
