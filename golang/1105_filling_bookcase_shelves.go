package leetcode

// LeetCode #1105 - Filling Bookcase Shelves
//
// Each suffix of books starts a shelf, and the cheapest split tries every prefix that still fits the shelf width.
func minHeightShelves(books [][]int, shelfWidth int) int {
	best := make([]int, len(books)+1)
	for start := len(books) - 1; start >= 0; start-- {
		width, height := 0, 0
		best[start] = 1 << 30
		for end := start; end < len(books); end++ {
			width += books[end][0]
			if width > shelfWidth {
				break
			}
			height = max(height, books[end][1])
			best[start] = min(best[start], height+best[end+1])
		}
	}
	return best[0]
}
