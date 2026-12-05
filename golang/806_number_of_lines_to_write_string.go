package leetcode

// LeetCode #806 - Number of Lines To Write String
//
// A letter that would pass 100 units starts the next line.
func numberOfLines(widths []int, s string) []int {
	lines, used := 1, 0
	for i := 0; i < len(s); i++ {
		width := widths[s[i]-'a']
		if used+width > 100 {
			lines++
			used = width
			continue
		}
		used += width
	}
	return []int{lines, used}
}
