package leetcode

// LeetCode #851 - Loud and Rich
//
// A richer person points toward the quieter people they can claim, and each answer is remembered.
func loudAndRich(richer [][]int, quiet []int) []int {
	graph := make([][]int, len(quiet))
	for _, pair := range richer {
		graph[pair[1]] = append(graph[pair[1]], pair[0])
	}
	answer := make([]int, len(quiet))
	for i := range answer {
		answer[i] = -1
	}
	var quietest func(int) int
	quietest = func(person int) int {
		if answer[person] >= 0 {
			return answer[person]
		}
		best := person
		for _, richerPerson := range graph[person] {
			candidate := quietest(richerPerson)
			if quiet[candidate] < quiet[best] {
				best = candidate
			}
		}
		answer[person] = best
		return best
	}
	for person := range quiet {
		quietest(person)
	}
	return answer
}
