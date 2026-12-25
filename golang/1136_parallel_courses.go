package leetcode

// LeetCode #1136 - Parallel Courses
//
// Each semester takes every course whose prerequisites are already done, and leftover courses mean a cycle.
func minimumSemesters(n int, relations [][]int) int {
	graph := make([][]int, n+1)
	indegree := make([]int, n+1)
	for _, relation := range relations {
		graph[relation[0]] = append(graph[relation[0]], relation[1])
		indegree[relation[1]]++
	}
	queue := []int{}
	for course := 1; course <= n; course++ {
		if indegree[course] == 0 {
			queue = append(queue, course)
		}
	}
	semesters, taken := 0, 0
	for len(queue) > 0 {
		semesters++
		for size := len(queue); size > 0; size-- {
			course := queue[0]
			queue = queue[1:]
			taken++
			for _, next := range graph[course] {
				indegree[next]--
				if indegree[next] == 0 {
					queue = append(queue, next)
				}
			}
		}
	}
	if taken == n {
		return semesters
	}
	return -1
}
