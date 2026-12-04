package leetcode

// LeetCode #781 - Rabbits in Forest
//
// Rabbits that give the same answer share groups of that size plus one.
func numRabbits(answers []int) int {
	count := map[int]int{}
	for _, answer := range answers {
		count[answer]++
	}
	total := 0
	for answer, rabbits := range count {
		group := answer + 1
		groups := (rabbits + group - 1) / group
		total += groups * group
	}
	return total
}
