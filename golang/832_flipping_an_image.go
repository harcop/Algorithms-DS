package leetcode

// LeetCode #832 - Flipping an Image
//
// Each row is reversed, and every bit is inverted.
func flipAndInvertImage(image [][]int) [][]int {
	for _, row := range image {
		for i, j := 0, len(row)-1; i <= j; i, j = i+1, j-1 {
			row[i], row[j] = row[j]^1, row[i]^1
		}
	}
	return image
}
