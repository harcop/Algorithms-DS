package leetcode

// LeetCode #1124 - Longest Well-Performing Interval
//
// Tiring days count as +1 and the rest as -1, and the longest prefix whose score later rises by one is kept.
func longestWPI(hours []int) int {
	score, best := 0, 0
	first := map[int]int{}
	for i, hoursWorked := range hours {
		if hoursWorked > 8 {
			score++
		} else {
			score--
		}
		if score > 0 {
			best = i + 1
		} else if start, ok := first[score-1]; ok && i-start > best {
			best = i - start
		}
		if _, ok := first[score]; !ok {
			first[score] = i
		}
	}
	return best
}
