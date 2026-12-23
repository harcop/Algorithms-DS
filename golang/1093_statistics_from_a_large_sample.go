package leetcode

// LeetCode #1093 - Statistics from a Large Sample
//
// The frequency table yields the ends, the mean, the mode, and the middle values needed for the median.
func sampleStats(count []int) []float64 {
	minimum, maximum, mode := -1, 0, 0
	total, sum := int64(0), int64(0)
	bestCount := 0
	for value, freq := range count {
		if freq == 0 {
			continue
		}
		if minimum == -1 {
			minimum = value
		}
		maximum = value
		total += int64(freq)
		sum += int64(value) * int64(freq)
		if freq > bestCount {
			bestCount = freq
			mode = value
		}
	}
	median := 0.0
	needLeft, needRight := int((total+1)/2), int((total+2)/2)
	seen, left := 0, -1
	for value, freq := range count {
		seen += freq
		if left == -1 && seen >= needLeft {
			left = value
		}
		if seen >= needRight {
			median = float64(left+value) / 2
			break
		}
	}
	return []float64{float64(minimum), float64(maximum), float64(sum) / float64(total), median, float64(mode)}
}
