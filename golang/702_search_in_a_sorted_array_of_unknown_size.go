package leetcode

import "math"

// ArrayReader reports the value at an index, or the out-of-bounds sentinel past the end.
type ArrayReader interface {
	Get(index int) int
}

// LeetCode #702 - Search in a Sorted Array of Unknown Size
//
// LeetCode names this search; that name already belongs to search in a rotated array (#33).
// Doubling finds a bound, then binary search runs inside it.
func searchUnknownSize(reader ArrayReader, target int) int {
	lo, hi := 0, 1
	for reader.Get(hi) < target {
		lo = hi
		if hi > math.MaxInt32/2 {
			break
		}
		hi *= 2
	}
	for lo <= hi {
		mid := lo + (hi-lo)/2
		value := reader.Get(mid)
		if value == target {
			return mid
		}
		if value < target {
			lo = mid + 1
			continue
		}
		hi = mid - 1
	}
	return -1
}
