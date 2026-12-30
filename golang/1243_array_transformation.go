package leetcode

// LeetCode #1243 - Array Transformation
//
// Interior values move one step toward their neighbors until no value is a strict local minimum or maximum.
func transformArray(arr []int) []int {
	current := append([]int(nil), arr...)
	for {
		next := append([]int(nil), current...)
		changed := false
		for i := 1; i < len(current)-1; i++ {
			if current[i] < current[i-1] && current[i] < current[i+1] {
				next[i]++
				changed = true
				continue
			}
			if current[i] > current[i-1] && current[i] > current[i+1] {
				next[i]--
				changed = true
			}
		}
		if !changed {
			return current
		}
		current = next
	}
}
