package leetcode

// LeetCode #838 - Push Dominoes
//
// Rightward force and leftward force meet in the middle, and the stronger side decides the fall.
func pushDominoes(dominoes string) string {
	n := len(dominoes)
	force := make([]int, n)
	right := 0
	for i := 0; i < n; i++ {
		switch dominoes[i] {
		case 'R':
			right = n
		case 'L':
			right = 0
		default:
			if right > 0 {
				right--
			}
		}
		force[i] += right
	}
	left := 0
	for i := n - 1; i >= 0; i-- {
		switch dominoes[i] {
		case 'L':
			left = n
		case 'R':
			left = 0
		default:
			if left > 0 {
				left--
			}
		}
		force[i] -= left
	}
	out := []byte(dominoes)
	for i, value := range force {
		switch {
		case value > 0:
			out[i] = 'R'
		case value < 0:
			out[i] = 'L'
		}
	}
	return string(out)
}
