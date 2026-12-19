package leetcode

// LeetCode #1013 - Partition Array Into Three Parts With Equal Sum
//
// The array splits when two prefixes each reach one third of the total and a non-empty suffix remains.
func canThreePartsEqualSum(arr []int) bool {
	total := 0
	for _, value := range arr {
		total += value
	}
	if total%3 != 0 {
		return false
	}
	target := total / 3
	parts, running := 0, 0
	for i, value := range arr {
		running += value
		if running != target {
			continue
		}
		parts++
		running = 0
		if parts == 2 && i < len(arr)-1 {
			return true
		}
	}
	return false
}
