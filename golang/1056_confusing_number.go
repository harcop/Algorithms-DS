package leetcode

// LeetCode #1056 - Confusing Number
//
// Digits that survive a half turn are reversed into a new number, and the number is confusing when that result differs.
func confusingNumber(n int) bool {
	rotatedDigit := map[int]int{0: 0, 1: 1, 6: 9, 8: 8, 9: 6}
	original, rotated := n, 0
	for n > 0 {
		digit := n % 10
		next, ok := rotatedDigit[digit]
		if !ok {
			return false
		}
		rotated = rotated*10 + next
		n /= 10
	}
	return rotated != original
}
