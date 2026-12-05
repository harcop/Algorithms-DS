package leetcode

// LeetCode #818 - Race Car
//
// Accelerating doubles the speed, and reversing is tried only when the car is still near the target.
func racecar(target int) int {
	type car struct{ pos, speed int }
	queue := []car{{0, 1}}
	seen := map[car]bool{{0, 1}: true}
	steps := 0
	for len(queue) > 0 {
		next := []car{}
		for _, cur := range queue {
			if cur.pos == target {
				return steps
			}
			ahead := car{cur.pos + cur.speed, cur.speed * 2}
			if ahead.pos > -target && ahead.pos < target*2 && !seen[ahead] {
				seen[ahead] = true
				next = append(next, ahead)
			}
			reverseSpeed := -1
			if cur.speed < 0 {
				reverseSpeed = 1
			}
			turned := car{cur.pos, reverseSpeed}
			if !seen[turned] {
				seen[turned] = true
				next = append(next, turned)
			}
		}
		queue = next
		steps++
	}
	return -1
}
