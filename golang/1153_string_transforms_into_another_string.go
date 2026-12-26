package leetcode

// LeetCode #1153 - String Transforms Into Another String
//
// Each letter may map to only one target, and a spare letter is needed unless the strings are already equal.
func canConvert(str1 string, str2 string) bool {
	if str1 == str2 {
		return true
	}
	used := [26]bool{}
	unique := 0
	for i := 0; i < len(str2); i++ {
		index := str2[i] - 'a'
		if !used[index] {
			used[index] = true
			unique++
		}
	}
	if unique == 26 {
		return false
	}
	mapped := [26]byte{}
	for i := 0; i < len(str1); i++ {
		from, to := str1[i]-'a', str2[i]
		if mapped[from] == 0 {
			mapped[from] = to
			continue
		}
		if mapped[from] != to {
			return false
		}
	}
	return true
}
