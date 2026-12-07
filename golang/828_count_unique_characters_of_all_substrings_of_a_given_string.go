package leetcode

// LeetCode #828 - Count Unique Characters of All Substrings of a Given String
//
// An occurrence is unique in the substrings that reach it but stop before the same letter on either side.
func uniqueLetterString(s string) int {
	pos := [26][]int{}
	for c := range pos {
		pos[c] = []int{-1}
	}
	for i := 0; i < len(s); i++ {
		pos[s[i]-'A'] = append(pos[s[i]-'A'], i)
	}
	total := 0
	for c := range pos {
		pos[c] = append(pos[c], len(s))
		for i := 1; i < len(pos[c])-1; i++ {
			total += (pos[c][i] - pos[c][i-1]) * (pos[c][i+1] - pos[c][i])
		}
	}
	return total
}
