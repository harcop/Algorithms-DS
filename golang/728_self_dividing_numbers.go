package leetcode

// LeetCode #728 - Self Dividing Numbers
//
// A number qualifies when it has no zero digit and every digit divides it.
func selfDividingNumbers(left, right int) []int {
	var out []int
	for n := left; n <= right; n++ {
		if selfDividing(n) {
			out = append(out, n)
		}
	}
	return out
}

func selfDividing(n int) bool {
	for value := n; value > 0; value /= 10 {
		digit := value % 10
		if digit == 0 || n%digit != 0 {
			return false
		}
	}
	return true
}
