package leetcode

// LeetCode #739 - Daily Temperatures
//
// A decreasing stack waits for a warmer day, and that day answers every index it beats.
func dailyTemperatures(temperatures []int) []int {
	answer := make([]int, len(temperatures))
	var stack []int
	for i, temperature := range temperatures {
		for len(stack) > 0 && temperatures[stack[len(stack)-1]] < temperature {
			previous := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			answer[previous] = i - previous
		}
		stack = append(stack, i)
	}
	return answer
}
