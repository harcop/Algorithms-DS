package leetcode

// LeetCode #727 - Minimum Window Subsequence
//
// LeetCode names this minWindow; that name already belongs to the substring version (#76).
// Each start that matches the first character is extended to cover t, then pulled in from the left.
func minWindowSubsequence(s, t string) string {
	best := ""
	for start := 0; start < len(s); start++ {
		if s[start] != t[0] {
			continue
		}
		matched := 0
		end := start
		for ; end < len(s); end++ {
			if s[end] == t[matched] {
				matched++
				if matched == len(t) {
					break
				}
			}
		}
		if matched < len(t) {
			break
		}
		matched = len(t) - 1
		left := end
		for ; left >= start; left-- {
			if s[left] == t[matched] {
				matched--
				if matched < 0 {
					break
				}
			}
		}
		if best == "" || end-left+1 < len(best) {
			best = s[left : end+1]
		}
	}
	return best
}
