package leetcode

// LeetCode #1306 - Jump Game III
//
// Each reachable index may jump left or right by its value, and the search succeeds when a zero is found.
func canReach(arr []int, start int) bool {
	seen := make([]bool, len(arr))
	queue := []int{start}
	seen[start] = true
	for len(queue) > 0 {
		index := queue[0]
		queue = queue[1:]
		if arr[index] == 0 {
			return true
		}
		for _, next := range []int{index + arr[index], index - arr[index]} {
			if next < 0 || next >= len(arr) || seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	return false
}
