package leetcode

// LeetCode #878 - Nth Magical Number
//
// Binary search counts how many values up to the middle are divisible by a or b.
func nthMagicalNumber(n int, a int, b int) int {
	const mod = 1_000_000_007
	low, high := int64(min(a, b)), int64(n)*int64(min(a, b))
	step := int64(a) / int64(gcd(a, b)) * int64(b)
	for low < high {
		mid := (low + high) / 2
		count := mid/int64(a) + mid/int64(b) - mid/step
		if count >= int64(n) {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return int(low % mod)
}
