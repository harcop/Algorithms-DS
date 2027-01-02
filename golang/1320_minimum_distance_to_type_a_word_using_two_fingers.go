package leetcode

// LeetCode #1320 - Minimum Distance to Type a Word Using Two Fingers
//
// After each letter, one finger sits on that letter and the other finger's last letter decides the remaining cost.
func minimumDistance(word string) int {
	const unused = 26
	prev := make([]int, 27)
	for i := range prev {
		prev[i] = 1 << 30
	}
	prev[unused] = 0
	for i := 1; i < len(word); i++ {
		curr := make([]int, 27)
		for j := range curr {
			curr[j] = 1 << 30
		}
		from, to := int(word[i-1]-'A'), int(word[i]-'A')
		for other := 0; other <= unused; other++ {
			if prev[other] == 1<<30 {
				continue
			}
			curr[other] = min(curr[other], prev[other]+fingerDistance(from, to))
			move := prev[other]
			if other != unused {
				move += fingerDistance(other, to)
			}
			curr[from] = min(curr[from], move)
		}
		prev = curr
	}
	best := prev[0]
	for _, cost := range prev[1:] {
		best = min(best, cost)
	}
	return best
}

func fingerDistance(from, to int) int {
	return absInt(from/6-to/6) + absInt(from%6-to%6)
}
