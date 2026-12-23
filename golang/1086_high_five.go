package leetcode

import "sort"

// LeetCode #1086 - High Five
//
// Each student's scores are sorted, and the top five are averaged with integer division in student-id order.
func highFive(items [][]int) [][]int {
	scores := map[int][]int{}
	maxID := 0
	for _, item := range items {
		scores[item[0]] = append(scores[item[0]], item[1])
		if item[0] > maxID {
			maxID = item[0]
		}
	}
	answer := [][]int{}
	for id := 1; id <= maxID; id++ {
		values := scores[id]
		if len(values) == 0 {
			continue
		}
		sort.Ints(values)
		sum := 0
		for i := len(values) - 5; i < len(values); i++ {
			sum += values[i]
		}
		answer = append(answer, []int{id, sum / 5})
	}
	return answer
}
