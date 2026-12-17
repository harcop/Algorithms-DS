package leetcode

// LeetCode #985 - Sum of Even Numbers After Queries
//
// The running even sum drops a value before it changes and adds it back when the new value is even.
func sumEvenAfterQueries(nums []int, queries [][]int) []int {
	even := 0
	for _, value := range nums {
		if value%2 == 0 {
			even += value
		}
	}
	sums := make([]int, len(queries))
	for i, query := range queries {
		index := query[1]
		if nums[index]%2 == 0 {
			even -= nums[index]
		}
		nums[index] += query[0]
		if nums[index]%2 == 0 {
			even += nums[index]
		}
		sums[i] = even
	}
	return sums
}
