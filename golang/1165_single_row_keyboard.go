package leetcode

// LeetCode #1165 - Single-Row Keyboard
//
// Each letter costs the distance from the finger's current key to that letter's key.
func calculateTime(keyboard string, word string) int {
	position := [26]int{}
	for i := 0; i < len(keyboard); i++ {
		position[keyboard[i]-'a'] = i
	}
	time, finger := 0, 0
	for i := 0; i < len(word); i++ {
		next := position[word[i]-'a']
		delta := next - finger
		if delta < 0 {
			delta = -delta
		}
		time += delta
		finger = next
	}
	return time
}
