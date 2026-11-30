package leetcode

// LeetCode #740 - Delete and Earn
//
// Points of the same value are pooled, and taking a value forbids the values on either side.
func deleteAndEarn(nums []int) int {
	points := map[int]int{}
	maxValue := 0
	for _, num := range nums {
		points[num] += num
		maxValue = max(maxValue, num)
	}
	previous, current := 0, 0
	for value := 1; value <= maxValue; value++ {
		previous, current = current, max(current, previous+points[value])
	}
	return current
}
