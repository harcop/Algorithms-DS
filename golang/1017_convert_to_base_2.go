package leetcode

// LeetCode #1017 - Convert to Base -2
//
// Each step takes the remainder modulo -2, and a negative remainder is rewritten as a positive digit by carrying one.
func baseNeg2(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n != 0 {
		remainder := n % -2
		n /= -2
		if remainder < 0 {
			remainder += 2
			n++
		}
		digits = append(digits, byte('0'+remainder))
	}
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return string(digits)
}
