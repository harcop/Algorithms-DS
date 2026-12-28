package leetcode

import "sort"

// LeetCode #1183 - Maximum Number of Ones
//
// Cells that share a position inside the side-length tile repeat together, and the maxOnes most repeated positions are filled.
func maximumNumberOfOnes(width int, height int, sideLength int, maxOnes int) int {
	repeats := make([]int, sideLength*sideLength)
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			repeats[(row%sideLength)*sideLength+col%sideLength]++
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(repeats)))
	total := 0
	for _, count := range repeats[:maxOnes] {
		total += count
	}
	return total
}
