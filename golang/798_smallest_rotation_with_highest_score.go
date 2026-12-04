package leetcode

// LeetCode #798 - Smallest Rotation with Highest Score
//
// Each value scores on a span of rotations, and the smallest rotation with the highest total wins.
func bestRotation(nums []int) int {
	n := len(nums)
	diff := make([]int, n+1)
	for i, value := range nums {
		start := (i + 1) % n
		end := (i - value + n) % n
		if start <= end {
			diff[start]++
			diff[end+1]--
			continue
		}
		diff[0]++
		diff[end+1]--
		diff[start]++
	}
	bestK, best, score := 0, -1, 0
	for k := 0; k < n; k++ {
		score += diff[k]
		if score > best {
			best = score
			bestK = k
		}
	}
	return bestK
}
