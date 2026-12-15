package leetcode

// LeetCode #953 - Verifying an Alien Dictionary
//
// Each letter is ranked by the alien alphabet, and every adjacent pair must already be in that order.
func isAlienSorted(words []string, order string) bool {
	var rank [26]int
	for i := 0; i < len(order); i++ {
		rank[order[i]-'a'] = i
	}
	for i := 1; i < len(words); i++ {
		if alienAfter(words[i-1], words[i], rank) {
			return false
		}
	}
	return true
}

func alienAfter(left, right string, rank [26]int) bool {
	limit := len(left)
	if len(right) < limit {
		limit = len(right)
	}
	for i := 0; i < limit; i++ {
		if left[i] == right[i] {
			continue
		}
		return rank[left[i]-'a'] > rank[right[i]-'a']
	}
	return len(left) > len(right)
}
