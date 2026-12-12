package leetcode

// LeetCode #909 - Snakes and Ladders
//
// Labels follow the boustrophedon board, and each roll is one step of a breadth-first search that takes a snake or ladder on landing.
func snakesAndLadders(board [][]int) int {
	n := len(board)
	target := n * n
	destination := func(label int) int {
		label--
		rowFromBottom := label / n
		col := label % n
		if rowFromBottom%2 == 1 {
			col = n - 1 - col
		}
		if jump := board[n-1-rowFromBottom][col]; jump != -1 {
			return jump
		}
		return label + 1
	}
	dist := make([]int, target+1)
	for i := range dist {
		dist[i] = -1
	}
	dist[1] = 0
	queue := []int{1}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for step := 1; step <= 6 && current+step <= target; step++ {
			next := destination(current + step)
			if next == target {
				return dist[current] + 1
			}
			if dist[next] == -1 {
				dist[next] = dist[current] + 1
				queue = append(queue, next)
			}
		}
	}
	return -1
}
