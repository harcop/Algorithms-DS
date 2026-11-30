package leetcode

// LeetCode #735 - Asteroid Collision
//
// A right-moving asteroid meets a left-moving one, and the smaller one is destroyed.
func asteroidCollision(asteroids []int) []int {
	var stack []int
	for _, rock := range asteroids {
		alive := true
		for alive && rock < 0 && len(stack) > 0 && stack[len(stack)-1] > 0 {
			top := stack[len(stack)-1]
			if top < -rock {
				stack = stack[:len(stack)-1]
				continue
			}
			if top == -rock {
				stack = stack[:len(stack)-1]
			}
			alive = false
		}
		if alive {
			stack = append(stack, rock)
		}
	}
	return stack
}
