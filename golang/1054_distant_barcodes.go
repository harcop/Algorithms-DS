package leetcode

// LeetCode #1054 - Distant Barcodes
//
// The most common barcode fills every other slot, and the remaining barcodes fill the gaps that are left.
func rearrangeBarcodes(barcodes []int) []int {
	count := map[int]int{}
	most, frequency := barcodes[0], 0
	for _, code := range barcodes {
		count[code]++
		if count[code] > frequency {
			most, frequency = code, count[code]
		}
	}
	answer := make([]int, len(barcodes))
	index := 0
	place := func(code int) {
		for count[code] > 0 {
			answer[index] = code
			count[code]--
			index += 2
			if index >= len(answer) {
				index = 1
			}
		}
	}
	place(most)
	for code := range count {
		place(code)
	}
	return answer
}
