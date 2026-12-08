package leetcode

// LeetCode #859 - Buddy Strings
//
// One swap of two letters must turn the first string into the second, including a repeated letter when they already match.
func buddyStrings(s string, goal string) bool {
	if len(s) != len(goal) {
		return false
	}
	if s == goal {
		var count [26]int
		for i := 0; i < len(s); i++ {
			count[s[i]-'a']++
			if count[s[i]-'a'] > 1 {
				return true
			}
		}
		return false
	}
	first, second := -1, -1
	for i := 0; i < len(s); i++ {
		if s[i] == goal[i] {
			continue
		}
		if first < 0 {
			first = i
			continue
		}
		if second >= 0 {
			return false
		}
		second = i
	}
	return second >= 0 && s[first] == goal[second] && s[second] == goal[first]
}
