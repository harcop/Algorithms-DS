package leetcode

// LeetCode #1122 - Relative Sort Array
//
// Values are counted first, then written in the order of arr2, and leftover values follow in ascending order.
func relativeSortArray(arr1 []int, arr2 []int) []int {
	count := make([]int, 1001)
	low, high := 1001, 0
	for _, value := range arr1 {
		count[value]++
		if value < low {
			low = value
		}
		if value > high {
			high = value
		}
	}
	answer := make([]int, 0, len(arr1))
	for _, value := range arr2 {
		for count[value] > 0 {
			answer = append(answer, value)
			count[value]--
		}
	}
	for value := low; value <= high; value++ {
		for count[value] > 0 {
			answer = append(answer, value)
			count[value]--
		}
	}
	return answer
}
