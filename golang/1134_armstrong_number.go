package leetcode

// LeetCode #1134 - Armstrong Number
//
// Each digit is raised to the digit count, and the number is Armstrong when that sum equals the original value.
func isArmstrong(n int) bool {
	digits := 0
	for value := n; value > 0; value /= 10 {
		digits++
	}
	sum := 0
	for value := n; value > 0; value /= 10 {
		digit := value % 10
		power := 1
		for i := 0; i < digits; i++ {
			power *= digit
		}
		sum += power
	}
	return sum == n
}
