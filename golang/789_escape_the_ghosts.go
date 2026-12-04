package leetcode

// LeetCode #789 - Escape The Ghosts
//
// You escape when your distance to the target is shorter than every ghost's.
func escapeGhosts(ghosts [][]int, target []int) bool {
	need := absDelta(target[0]) + absDelta(target[1])
	for _, ghost := range ghosts {
		have := absDelta(ghost[0]-target[0]) + absDelta(ghost[1]-target[1])
		if have <= need {
			return false
		}
	}
	return true
}

func absDelta(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
