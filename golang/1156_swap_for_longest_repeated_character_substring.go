package leetcode

// LeetCode #1156 - Swap For Longest Repeated Character Substring
//
// A run can grow by one distant copy of the same letter, or join the next run of that letter across a single gap.
func maxRepOpt1(text string) int {
	count := [26]int{}
	for i := 0; i < len(text); i++ {
		count[text[i]-'a']++
	}
	best := 0
	for i := 0; i < len(text); {
		j := i
		for j < len(text) && text[j] == text[i] {
			j++
		}
		left := j - i
		k := j + 1
		for k < len(text) && text[k] == text[i] {
			k++
		}
		right := 0
		if j < len(text) {
			right = k - j - 1
		}
		candidate := left + right + 1
		if candidate > count[text[i]-'a'] {
			candidate = count[text[i]-'a']
		}
		if candidate > best {
			best = candidate
		}
		i = j
	}
	return best
}
