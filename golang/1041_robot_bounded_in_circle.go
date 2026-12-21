package leetcode

// LeetCode #1041 - Robot Bounded In Circle
//
// One pass stays bounded when the robot is back at the origin or no longer facing north.
func isRobotBounded(instructions string) bool {
	x, y, facing := 0, 0, 0
	steps := [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	for i := 0; i < len(instructions); i++ {
		switch instructions[i] {
		case 'G':
			x += steps[facing][0]
			y += steps[facing][1]
		case 'L':
			facing = (facing + 3) % 4
		case 'R':
			facing = (facing + 1) % 4
		}
	}
	return (x == 0 && y == 0) || facing != 0
}
