package leetcode

// LeetCode #1295 - Find Numbers with Even Number of Digits
//
// Each number is reduced by tens until no digits remain, and even digit counts are tallied.
func findNumbers(nums []int) int {
	count := 0
	for _, value := range nums {
		digits := 0
		for value > 0 {
			digits++
			value /= 10
		}
		if digits%2 == 0 {
			count++
		}
	}
	return count
}
