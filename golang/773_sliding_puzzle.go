package leetcode

import "strings"

// LeetCode #773 - Sliding Puzzle
//
// The empty cell swaps with a neighbor, and a breadth-first search looks for 123450.
func slidingPuzzle(board [][]int) int {
	start := make([]byte, 6)
	for r := 0; r < 2; r++ {
		for c := 0; c < 3; c++ {
			start[r*3+c] = byte('0' + board[r][c])
		}
	}
	const target = "123450"
	if string(start) == target {
		return 0
	}
	neighbors := [6][]int{{1, 3}, {0, 2, 4}, {1, 5}, {0, 4}, {1, 3, 5}, {2, 4}}
	type step struct {
		state string
		dist  int
	}
	queue := []step{{string(start), 0}}
	seen := map[string]bool{string(start): true}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		zero := strings.IndexByte(cur.state, '0')
		buf := []byte(cur.state)
		for _, next := range neighbors[zero] {
			buf[zero], buf[next] = buf[next], buf[zero]
			state := string(buf)
			buf[zero], buf[next] = buf[next], buf[zero]
			if seen[state] {
				continue
			}
			if state == target {
				return cur.dist + 1
			}
			seen[state] = true
			queue = append(queue, step{state, cur.dist + 1})
		}
	}
	return -1
}
