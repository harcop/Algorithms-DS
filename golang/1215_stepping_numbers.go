package leetcode

import "sort"

// LeetCode #1215 - Stepping Numbers
//
// Every stepping number grows by appending a digit one away from its last digit, and the ones inside the range are sorted.
func countSteppingNumbers(low int, high int) []int {
	answer := []int{}
	if low == 0 {
		answer = append(answer, 0)
	}
	queue := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	for len(queue) > 0 {
		value := queue[0]
		queue = queue[1:]
		if value > high {
			continue
		}
		if value >= low {
			answer = append(answer, value)
		}
		last := value % 10
		if last > 0 {
			queue = append(queue, value*10+last-1)
		}
		if last < 9 {
			queue = append(queue, value*10+last+1)
		}
	}
	sort.Ints(answer)
	return answer
}
