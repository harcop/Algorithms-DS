package leetcode

// LeetCode #1250 - Check If It Is a Good Array
//
// Integer combinations of the values can make 1 exactly when the greatest common divisor of the whole array is 1.
func isGoodArray(nums []int) bool {
	value := nums[0]
	for _, next := range nums[1:] {
		value = gcd(value, next)
	}
	return value == 1
}
