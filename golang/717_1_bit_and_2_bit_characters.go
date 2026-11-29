package leetcode

// LeetCode #717 - 1-bit and 2-bit Characters
//
// A 1 consumes the next bit with it, so the last 0 is its own character only when the scan lands on it.
func isOneBitCharacter(bits []int) bool {
	i := 0
	for i < len(bits)-1 {
		if bits[i] == 1 {
			i += 2
			continue
		}
		i++
	}
	return i == len(bits)-1
}
