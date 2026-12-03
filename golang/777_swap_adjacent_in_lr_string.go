package leetcode

// LeetCode #777 - Swap Adjacent in LR String
//
// L can only move left and R can only move right, so their order stays and each one must not pass its target.
func canTransform(start string, end string) bool {
	i, j := 0, 0
	n := len(start)
	for i < n || j < n {
		for i < n && start[i] == 'X' {
			i++
		}
		for j < n && end[j] == 'X' {
			j++
		}
		if i == n || j == n {
			return i == n && j == n
		}
		if start[i] != end[j] {
			return false
		}
		if start[i] == 'L' && i < j {
			return false
		}
		if start[i] == 'R' && i > j {
			return false
		}
		i++
		j++
	}
	return true
}
