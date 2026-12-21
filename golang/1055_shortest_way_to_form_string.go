package leetcode

// LeetCode #1055 - Shortest Way to Form String
//
// Each pass through the source takes the next matching letters, and a letter that never appears cannot be formed.
func shortestWay(source string, target string) int {
	passes := 0
	index := 0
	for index < len(target) {
		before := index
		for j := 0; j < len(source) && index < len(target); j++ {
			if source[j] == target[index] {
				index++
			}
		}
		if index == before {
			return -1
		}
		passes++
	}
	return passes
}
