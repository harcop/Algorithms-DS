package leetcode

// LeetCode #756 - Pyramid Transition Matrix
//
// Every adjacent pair offers a block for the row above, and that row is built the same way.
func pyramidTransition(bottom string, allowed []string) bool {
	choices := map[string][]byte{}
	for _, block := range allowed {
		key := block[:2]
		choices[key] = append(choices[key], block[2])
	}
	memo := map[string]bool{}
	var can func(row string) bool
	var build func(row string, i int, above []byte) bool
	can = func(row string) bool {
		if len(row) == 1 {
			return true
		}
		if known, ok := memo[row]; ok {
			return known
		}
		ok := build(row, 0, nil)
		memo[row] = ok
		return ok
	}
	build = func(row string, i int, above []byte) bool {
		if i == len(row)-1 {
			return can(string(above))
		}
		for _, top := range choices[row[i:i+2]] {
			next := append(append([]byte{}, above...), top)
			if build(row, i+1, next) {
				return true
			}
		}
		return false
	}
	return can(bottom)
}
