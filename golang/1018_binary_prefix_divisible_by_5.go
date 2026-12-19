package leetcode

// LeetCode #1018 - Binary Prefix Divisible By 5
//
// The prefix value is kept only as a remainder modulo 5, which is enough to know when it divides evenly.
func prefixesDivBy5(nums []int) []bool {
	answer := make([]bool, len(nums))
	remainder := 0
	for i, bit := range nums {
		remainder = (remainder*2 + bit) % 5
		answer[i] = remainder == 0
	}
	return answer
}
