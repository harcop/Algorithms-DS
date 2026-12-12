package leetcode

// LeetCode #914 - X of a Kind in a Deck of Cards
//
// The group size has to divide every count, so it is their greatest common divisor.
func hasGroupsSizeX(deck []int) bool {
	count := map[int]int{}
	for _, card := range deck {
		count[card]++
	}
	group := 0
	for _, cards := range count {
		group = gcd(group, cards)
	}
	return group >= 2
}
