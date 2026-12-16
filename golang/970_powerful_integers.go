package leetcode

// LeetCode #970 - Powerful Integers
//
// Powers of x and y are added while the sum stays within the bound, and a base of 1 is used only once.
func powerfulIntegers(x int, y int, bound int) []int {
	seen := map[int]struct{}{}
	for left := 1; left < bound; left *= x {
		for right := 1; left+right <= bound; right *= y {
			seen[left+right] = struct{}{}
			if y == 1 {
				break
			}
		}
		if x == 1 {
			break
		}
	}
	values := make([]int, 0, len(seen))
	for value := range seen {
		values = append(values, value)
	}
	return values
}
