package leetcode

import "strings"

// LeetCode #819 - Most Common Word
//
// Words are counted without case, and the banned ones are left out of the tally.
func mostCommonWord(paragraph string, banned []string) string {
	skip := map[string]bool{}
	for _, word := range banned {
		skip[strings.ToLower(word)] = true
	}
	count := map[string]int{}
	best, freq := "", 0
	var b strings.Builder
	flush := func() {
		if b.Len() == 0 {
			return
		}
		word := b.String()
		b.Reset()
		if skip[word] {
			return
		}
		count[word]++
		if count[word] > freq {
			freq = count[word]
			best = word
		}
	}
	for i := 0; i < len(paragraph); i++ {
		c := paragraph[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c >= 'a' && c <= 'z' {
			b.WriteByte(c)
			continue
		}
		flush()
	}
	flush()
	return best
}
