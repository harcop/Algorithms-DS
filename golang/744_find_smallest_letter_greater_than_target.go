package leetcode

// LeetCode #744 - Find Smallest Letter Greater Than Target
//
// The letters are sorted, so the next one past the target wraps around to the front.
func nextGreatestLetter(letters []byte, target byte) byte {
	lo, hi := 0, len(letters)
	for lo < hi {
		mid := (lo + hi) / 2
		if letters[mid] <= target {
			lo = mid + 1
			continue
		}
		hi = mid
	}
	if lo == len(letters) {
		return letters[0]
	}
	return letters[lo]
}
