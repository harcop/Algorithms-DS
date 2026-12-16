package leetcode

// LeetCode #964 - Least Operators to Express Number
//
// Each base-x digit is written with that many powers, or borrowed from the next power when that costs less.
func leastOpsExpressTarget(x int, target int) int {
	positive, negative, power := 0, 0, 0
	for target > 0 {
		digit := target % x
		target /= x
		if power > 0 {
			nextPositive := min(digit*power+positive, (digit+1)*power+negative)
			nextNegative := min((x-digit)*power+positive, (x-digit-1)*power+negative)
			positive, negative = nextPositive, nextNegative
		} else {
			positive, negative = digit*2, (x-digit)*2
		}
		power++
	}
	return min(positive, power+negative) - 1
}
