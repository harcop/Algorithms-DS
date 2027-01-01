package leetcode

// LeetCode #1281 - Subtract the Product and Sum of Digits of an Integer
//
// Each digit updates a running product and a running sum, and the answer is their difference.
func subtractProductAndSum(n int) int {
	product, sum := 1, 0
	for n > 0 {
		digit := n % 10
		product *= digit
		sum += digit
		n /= 10
	}
	return product - sum
}
