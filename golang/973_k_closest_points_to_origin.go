package leetcode

import "sort"

// LeetCode #973 - K Closest Points to Origin
//
// Points are ordered by squared distance, and the first k of that order are returned.
func kClosest(points [][]int, k int) [][]int {
	sort.Slice(points, func(i, j int) bool {
		return distanceFromOrigin(points[i]) < distanceFromOrigin(points[j])
	})
	return points[:k]
}

func distanceFromOrigin(point []int) int {
	return point[0]*point[0] + point[1]*point[1]
}
