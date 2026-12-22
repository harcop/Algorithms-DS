package leetcode

// LeetCode #1079 - Letter Tile Possibilities
//
// Remaining letter counts are searched, and every choice of a still-available tile starts a new nonempty sequence.
func numTilePossibilities(tiles string) int {
	count := [26]int{}
	for i := 0; i < len(tiles); i++ {
		count[tiles[i]-'A']++
	}
	var walk func() int
	walk = func() int {
		total := 0
		for letter := 0; letter < 26; letter++ {
			if count[letter] == 0 {
				continue
			}
			total++
			count[letter]--
			total += walk()
			count[letter]++
		}
		return total
	}
	return walk()
}
