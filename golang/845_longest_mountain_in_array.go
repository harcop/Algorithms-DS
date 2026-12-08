package leetcode

// LeetCode #845 - Longest Mountain in Array
//
// A mountain climbs strictly and then descends strictly, and the longest such span is kept.
func longestMountain(arr []int) int {
	best := 0
	i := 1
	for i < len(arr) {
		for i < len(arr) && arr[i] == arr[i-1] {
			i++
		}
		up := 0
		for i < len(arr) && arr[i] > arr[i-1] {
			up++
			i++
		}
		down := 0
		for i < len(arr) && arr[i] < arr[i-1] {
			down++
			i++
		}
		if up > 0 && down > 0 {
			best = max(best, up+down+1)
		}
	}
	return best
}
