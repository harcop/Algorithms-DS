package leetcode

// LeetCode #1073 - Adding Two Negabinary Numbers
//
// Digits are added from the low end, and a carry of 2 becomes -1 in the next place because the base is -2.
func addNegabinary(arr1 []int, arr2 []int) []int {
	i, j := len(arr1)-1, len(arr2)-1
	carry := 0
	digits := []int{}
	for i >= 0 || j >= 0 || carry != 0 {
		sum := carry
		if i >= 0 {
			sum += arr1[i]
			i--
		}
		if j >= 0 {
			sum += arr2[j]
			j--
		}
		digits = append(digits, sum&1)
		carry = -(sum >> 1)
	}
	for len(digits) > 1 && digits[len(digits)-1] == 0 {
		digits = digits[:len(digits)-1]
	}
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return digits
}
