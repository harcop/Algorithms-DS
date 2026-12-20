package leetcode

import "math"

// LeetCode #1039 - Minimum Score Triangulation of Polygon
//
// Each span is split by a third vertex, and the best split adds that triangle to the scores of the two smaller spans.
func minScoreTriangulation(values []int) int {
	n := len(values)
	score := make([][]int, n)
	for i := range score {
		score[i] = make([]int, n)
	}
	for length := 2; length < n; length++ {
		for i := 0; i+length < n; i++ {
			j := i + length
			score[i][j] = math.MaxInt
			for k := i + 1; k < j; k++ {
				score[i][j] = min(score[i][j], score[i][k]+score[k][j]+values[i]*values[j]*values[k])
			}
		}
	}
	return score[0][n-1]
}
