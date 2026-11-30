package leetcode

// LeetCode #748 - Shortest Completing Word
//
// The plate's letters must all appear, and the shortest matching word is kept.
func shortestCompletingWord(licensePlate string, words []string) string {
	var need [26]int
	for i := 0; i < len(licensePlate); i++ {
		c := licensePlate[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c >= 'a' && c <= 'z' {
			need[c-'a']++
		}
	}
	best := ""
	for _, word := range words {
		var have [26]int
		for i := 0; i < len(word); i++ {
			have[word[i]-'a']++
		}
		ok := true
		for i := 0; i < 26; i++ {
			if have[i] < need[i] {
				ok = false
				break
			}
		}
		if ok && (best == "" || len(word) < len(best)) {
			best = word
		}
	}
	return best
}
