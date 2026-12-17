package leetcode

// LeetCode #989 - Add to Array-Form of Integer
//
// The integer is added from the last digit, and each carry continues into the next place.
func addToArrayForm(num []int, k int) []int {
	digits := []int{}
	for i := len(num) - 1; i >= 0 || k > 0; i-- {
		if i >= 0 {
			k += num[i]
		}
		digits = append(digits, k%10)
		k /= 10
	}
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return digits
}
