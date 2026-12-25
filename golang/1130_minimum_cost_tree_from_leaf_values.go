package leetcode

// LeetCode #1130 - Minimum Cost Tree From Leaf Values
//
// Each interval tries every split, adding the product of the two largest leaves to the cheapest left and right costs.
func mctFromLeafValues(arr []int) int {
	n := len(arr)
	cost := make([][]int, n)
	largest := make([][]int, n)
	for i := range cost {
		cost[i] = make([]int, n)
		largest[i] = make([]int, n)
	}
	for i := n - 1; i >= 0; i-- {
		largest[i][i] = arr[i]
		for j := i + 1; j < n; j++ {
			if largest[i][j-1] > arr[j] {
				largest[i][j] = largest[i][j-1]
			} else {
				largest[i][j] = arr[j]
			}
			cost[i][j] = 1 << 30
			for split := i; split < j; split++ {
				candidate := cost[i][split] + cost[split+1][j] + largest[i][split]*largest[split+1][j]
				if candidate < cost[i][j] {
					cost[i][j] = candidate
				}
			}
		}
	}
	return cost[0][n-1]
}
