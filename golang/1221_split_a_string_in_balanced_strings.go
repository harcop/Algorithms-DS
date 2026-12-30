package leetcode

// LeetCode #1221 - Split a String in Balanced Strings
//
// A running balance of L and R letters grows a split whenever the two counts meet again.
func balancedStringSplit(s string) int {
	balance, splits := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == 'L' {
			balance++
		} else {
			balance--
		}
		if balance == 0 {
			splits++
		}
	}
	return splits
}
