package leetcode

// LeetCode #835 - Image Overlap
//
// Every pair of ones votes for the shift that lines them up, and the most common shift wins.
func largestOverlap(img1 [][]int, img2 [][]int) int {
	n := len(img1)
	var ones1, ones2 [][2]int
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if img1[r][c] == 1 {
				ones1 = append(ones1, [2]int{r, c})
			}
			if img2[r][c] == 1 {
				ones2 = append(ones2, [2]int{r, c})
			}
		}
	}
	count := map[[2]int]int{}
	best := 0
	for _, a := range ones1 {
		for _, b := range ones2 {
			shift := [2]int{a[0] - b[0], a[1] - b[1]}
			count[shift]++
			best = max(best, count[shift])
		}
	}
	return best
}
