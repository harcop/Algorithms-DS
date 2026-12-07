package leetcode

// LeetCode #822 - Card Flipping Game
//
// A number that is printed on both sides of one card can never be hidden, so the smallest other number wins.
func flipgame(fronts []int, backs []int) int {
	same := map[int]bool{}
	for i := range fronts {
		if fronts[i] == backs[i] {
			same[fronts[i]] = true
		}
	}
	best := 0
	consider := func(value int) {
		if same[value] {
			return
		}
		if best == 0 || value < best {
			best = value
		}
	}
	for i := range fronts {
		consider(fronts[i])
		consider(backs[i])
	}
	return best
}
