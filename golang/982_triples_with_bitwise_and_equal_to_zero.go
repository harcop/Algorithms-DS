package leetcode

// LeetCode #982 - Triples with Bitwise AND Equal To Zero
//
// Subset sums count how many values avoid the bits a pair already set, and every pair is checked.
func countTriplets(nums []int) int {
	const bits = 16
	const maskLimit = 1 << bits
	count := make([]int, maskLimit)
	for _, value := range nums {
		count[value]++
	}
	for bit := 0; bit < bits; bit++ {
		step := 1 << bit
		for mask := 0; mask < maskLimit; mask++ {
			if mask&step != 0 {
				count[mask] += count[mask^step]
			}
		}
	}
	allBits := maskLimit - 1
	triples := 0
	for _, left := range nums {
		for _, right := range nums {
			triples += count[allBits^(left&right)]
		}
	}
	return triples
}
