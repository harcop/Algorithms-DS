package leetcode

// LeetCode #1272 - Remove Interval
//
// Each interval keeps the part that sits left of the cut and the part that sits right of the cut.
func removeInterval(intervals [][]int, toBeRemoved []int) [][]int {
	answer := [][]int{}
	left, right := toBeRemoved[0], toBeRemoved[1]
	for _, interval := range intervals {
		if interval[1] <= left || interval[0] >= right {
			answer = append(answer, interval)
			continue
		}
		if interval[0] < left {
			answer = append(answer, []int{interval[0], left})
		}
		if interval[1] > right {
			answer = append(answer, []int{right, interval[1]})
		}
	}
	return answer
}
