package leetcode

// LeetCode #936 - Stamping The Sequence
//
// Windows that still match the stamp are erased back to blanks, and those positions are replayed in reverse.
func movesToStamp(stamp string, target string) []int {
	text := []byte(target)
	width, length := len(stamp), len(target)
	replaced := 0
	moves := make([]int, 0)
	matches := func(start int) bool {
		changed := false
		for offset := 0; offset < width; offset++ {
			if text[start+offset] == '?' {
				continue
			}
			if text[start+offset] != stamp[offset] {
				return false
			}
			changed = true
		}
		return changed
	}
	for replaced < length {
		found := false
		for start := 0; start <= length-width; start++ {
			if !matches(start) {
				continue
			}
			for offset := 0; offset < width; offset++ {
				if text[start+offset] != '?' {
					text[start+offset] = '?'
					replaced++
				}
			}
			moves = append(moves, start)
			found = true
		}
		if !found {
			return []int{}
		}
	}
	for left, right := 0, len(moves)-1; left < right; left, right = left+1, right-1 {
		moves[left], moves[right] = moves[right], moves[left]
	}
	return moves
}
