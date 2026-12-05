package leetcode

// LeetCode #813 - Largest Sum of Averages
//
// Each extra group takes a new suffix, and the best score of the prefix before it is reused.
func largestSumOfAverages(nums []int, k int) float64 {
	n := len(nums)
	prefix := make([]float64, n+1)
	for i, value := range nums {
		prefix[i+1] = prefix[i] + float64(value)
	}
	average := func(left, right int) float64 {
		return (prefix[right] - prefix[left]) / float64(right-left)
	}
	score := make([]float64, n+1)
	for i := 1; i <= n; i++ {
		score[i] = average(0, i)
	}
	for groups := 2; groups <= k; groups++ {
		next := make([]float64, n+1)
		for end := groups; end <= n; end++ {
			for split := groups - 1; split < end; split++ {
				next[end] = max(next[end], score[split]+average(split, end))
			}
		}
		score = next
	}
	return score[n]
}
