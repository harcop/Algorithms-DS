package leetcode

// LeetCode #1228 - Missing Number In Arithmetic Progression
//
// The original common difference is the span divided by the remaining length, and the gap that skips that difference holds the missing value.
func missingNumberInAP(arr []int) int {
	diff := (arr[len(arr)-1] - arr[0]) / len(arr)
	for i := 1; i < len(arr); i++ {
		if arr[i]-arr[i-1] != diff {
			return arr[i-1] + diff
		}
	}
	return arr[0]
}
