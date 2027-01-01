package leetcode

// LeetCode #1297 - Maximum Number of Occurrences of a Substring
//
// A longer valid substring can only occur as often as its prefix of length minSize, so those shortest windows are counted.
func maxFreq(s string, maxLetters int, minSize int, maxSize int) int {
	count := map[string]int{}
	best := 0
	for i := 0; i+minSize <= len(s); i++ {
		window := s[i : i+minSize]
		unique := [26]int{}
		letters := 0
		for j := 0; j < minSize; j++ {
			index := window[j] - 'a'
			if unique[index] == 0 {
				letters++
			}
			unique[index]++
		}
		if letters > maxLetters {
			continue
		}
		count[window]++
		if count[window] > best {
			best = count[window]
		}
	}
	return best
}
