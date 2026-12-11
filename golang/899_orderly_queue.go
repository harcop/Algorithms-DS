package leetcode

import "sort"

// LeetCode #899 - Orderly Queue
//
// One allowed move only rotates the string, and two or more moves can rearrange it into sorted order.
func orderlyQueue(s string, k int) string {
	if k == 1 {
		best := s
		for i := 1; i < len(s); i++ {
			rotated := s[i:] + s[:i]
			if rotated < best {
				best = rotated
			}
		}
		return best
	}
	letters := []byte(s)
	sort.Slice(letters, func(i, j int) bool { return letters[i] < letters[j] })
	return string(letters)
}
