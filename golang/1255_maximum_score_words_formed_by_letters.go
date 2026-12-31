package leetcode

// LeetCode #1255 - Maximum Score Words Formed by Letters
//
// Every subset of words is tried, and a word is kept only while the remaining letters can still spell it.
func maxScoreWords(words []string, letters []byte, score []int) int {
	have := [26]int{}
	for _, letter := range letters {
		have[letter-'a']++
	}
	best := 0
	var search func(int, int)
	search = func(index, total int) {
		if total > best {
			best = total
		}
		if index == len(words) {
			return
		}
		search(index+1, total)
		need := [26]int{}
		wordScore := 0
		for i := 0; i < len(words[index]); i++ {
			letter := words[index][i] - 'a'
			need[letter]++
			wordScore += score[letter]
			if need[letter] > have[letter] {
				return
			}
		}
		for i := 0; i < 26; i++ {
			have[i] -= need[i]
		}
		search(index+1, total+wordScore)
		for i := 0; i < 26; i++ {
			have[i] += need[i]
		}
	}
	search(0, 0)
	return best
}
