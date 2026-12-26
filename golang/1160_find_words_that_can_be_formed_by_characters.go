package leetcode

// LeetCode #1160 - Find Words That Can Be Formed by Characters
//
// A word is kept when every letter appears no more often than it does in chars.
func countCharacters(words []string, chars string) int {
	have := [26]int{}
	for i := 0; i < len(chars); i++ {
		have[chars[i]-'a']++
	}
	total := 0
	for _, word := range words {
		need := [26]int{}
		ok := true
		for i := 0; i < len(word); i++ {
			index := word[i] - 'a'
			need[index]++
			if need[index] > have[index] {
				ok = false
				break
			}
		}
		if ok {
			total += len(word)
		}
	}
	return total
}
