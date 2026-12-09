package leetcode

// LeetCode #873 - Length of Longest Fibonacci Subsequence
//
// Each pair extends the sequence that ends on its two earlier values, when that earlier value exists.
func lenLongestFibSubseq(arr []int) int {
	index := make(map[int]int, len(arr))
	for i, value := range arr {
		index[value] = i
	}
	extra := make([][]int, len(arr))
	for i := range extra {
		extra[i] = make([]int, len(arr))
	}
	best := 0
	for end := 0; end < len(arr); end++ {
		for mid := 0; mid < end; mid++ {
			prev := arr[end] - arr[mid]
			if prev >= arr[mid] {
				continue
			}
			start, ok := index[prev]
			if !ok {
				continue
			}
			extra[mid][end] = extra[start][mid] + 1
			best = max(best, extra[mid][end]+2)
		}
	}
	return best
}
