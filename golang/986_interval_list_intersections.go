package leetcode

// LeetCode #986 - Interval List Intersections
//
// The overlap starts at the later of the two starts and ends at the earlier of the two ends.
func intervalIntersection(firstList [][]int, secondList [][]int) [][]int {
	overlaps := [][]int{}
	i, j := 0, 0
	for i < len(firstList) && j < len(secondList) {
		start := max(firstList[i][0], secondList[j][0])
		end := min(firstList[i][1], secondList[j][1])
		if start <= end {
			overlaps = append(overlaps, []int{start, end})
		}
		if firstList[i][1] < secondList[j][1] {
			i++
			continue
		}
		j++
	}
	return overlaps
}
