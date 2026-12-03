package leetcode

// LeetCode #780 - Reaching Points
//
// Working backwards, the larger coordinate loses copies of the smaller one until a start value is hit.
func reachingPoints(sx int, sy int, tx int, ty int) bool {
	for tx > sx && ty > sy {
		if tx > ty {
			tx %= ty
			continue
		}
		ty %= tx
	}
	if tx == sx && ty >= sy && (ty-sy)%sx == 0 {
		return true
	}
	return ty == sy && tx >= sx && (tx-sx)%sy == 0
}
