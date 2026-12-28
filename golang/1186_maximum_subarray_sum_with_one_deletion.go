package leetcode

// LeetCode #1186 - Maximum Subarray Sum with One Deletion
//
// Two running sums end at each index, one with no deletion and one that has already dropped an element.
func maximumSum(arr []int) int {
	kept, dropped, best := arr[0], 0, arr[0]
	for _, value := range arr[1:] {
		dropped = max(kept, dropped+value)
		kept = max(value, kept+value)
		best = max(best, kept, dropped)
	}
	return best
}
