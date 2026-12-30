package leetcode

// LeetCode #1237 - Find Positive Integer Solution for a Given Equation
//
// Because the hidden function grows with both inputs, one pointer walks x up while the other walks y down.
func findSolution(customFunction func(int, int) int, z int) [][]int {
	answer := [][]int{}
	x, y := 1, 1000
	for x <= 1000 && y >= 1 {
		value := customFunction(x, y)
		if value == z {
			answer = append(answer, []int{x, y})
			x++
			y--
			continue
		}
		if value < z {
			x++
			continue
		}
		y--
	}
	return answer
}
