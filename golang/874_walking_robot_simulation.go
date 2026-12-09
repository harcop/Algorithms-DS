package leetcode

// LeetCode #874 - Walking Robot Simulation
//
// The robot turns in place or walks forward until the next cell is blocked, keeping the farthest point reached.
func robotSim(commands []int, obstacles [][]int) int {
	blocked := make(map[[2]int]bool, len(obstacles))
	for _, obstacle := range obstacles {
		blocked[[2]int{obstacle[0], obstacle[1]}] = true
	}
	dirs := [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	x, y, facing, best := 0, 0, 0, 0
	for _, command := range commands {
		if command == -1 {
			facing = (facing + 1) % 4
			continue
		}
		if command == -2 {
			facing = (facing + 3) % 4
			continue
		}
		for step := 0; step < command; step++ {
			nextX, nextY := x+dirs[facing][0], y+dirs[facing][1]
			if blocked[[2]int{nextX, nextY}] {
				break
			}
			x, y = nextX, nextY
			best = max(best, x*x+y*y)
		}
	}
	return best
}
