package leetcode

// LeetCode #925 - Long Pressed Name
//
// Typed characters must follow the name, and a repeat is allowed only while the same key is held.
func isLongPressedName(name string, typed string) bool {
	i := 0
	for j := 0; j < len(typed); j++ {
		if i < len(name) && name[i] == typed[j] {
			i++
			continue
		}
		if j == 0 || typed[j] != typed[j-1] {
			return false
		}
	}
	return i == len(name)
}
