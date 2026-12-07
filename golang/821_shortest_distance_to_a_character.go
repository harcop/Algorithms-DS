package leetcode

// LeetCode #821 - Shortest Distance to a Character
//
// Two sweeps keep the nearest occurrence of the character from each side.
func shortestToChar(s string, c byte) []int {
	n := len(s)
	dist := make([]int, n)
	prev := -n
	for i := 0; i < n; i++ {
		if s[i] == c {
			prev = i
		}
		dist[i] = i - prev
	}
	prev = n * 2
	for i := n - 1; i >= 0; i-- {
		if s[i] == c {
			prev = i
		}
		dist[i] = min(dist[i], prev-i)
	}
	return dist
}
