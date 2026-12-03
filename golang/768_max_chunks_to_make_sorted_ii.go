package leetcode

// LeetCode #768 - Max Chunks To Make Sorted II
//
// LeetCode names this maxChunksToSorted; that name belongs to the permutation version (#769).
// A chunk ends where the largest value so far is no larger than everything after it.
func maxChunksToSortedII(arr []int) int {
	n := len(arr)
	leftMax := make([]int, n)
	leftMax[0] = arr[0]
	for i := 1; i < n; i++ {
		leftMax[i] = max(leftMax[i-1], arr[i])
	}
	rightMin := arr[n-1]
	chunks := 1
	for i := n - 2; i >= 0; i-- {
		if leftMax[i] <= rightMin {
			chunks++
		}
		rightMin = min(rightMin, arr[i])
	}
	return chunks
}
