package leetcode

// LeetCode #1340 - Jump Game V
//
// From each index the search walks left and right while the landing index is strictly lower and within d steps.
func maxJumps(arr []int, d int) int {
	memo := make([]int, len(arr))
	var bestFrom func(int) int
	bestFrom = func(index int) int {
		if memo[index] != 0 {
			return memo[index]
		}
		best := 1
		for next := index + 1; next < len(arr) && next <= index+d && arr[next] < arr[index]; next++ {
			best = max(best, 1+bestFrom(next))
		}
		for next := index - 1; next >= 0 && next >= index-d && arr[next] < arr[index]; next-- {
			best = max(best, 1+bestFrom(next))
		}
		memo[index] = best
		return best
	}
	answer := 1
	for i := range arr {
		answer = max(answer, bestFrom(i))
	}
	return answer
}
