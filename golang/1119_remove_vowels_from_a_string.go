package leetcode

// LeetCode #1119 - Remove Vowels from a String
//
// Each letter is kept unless it is one of the five vowels.
func removeVowels(s string) string {
	kept := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 'a', 'e', 'i', 'o', 'u':
			continue
		}
		kept = append(kept, s[i])
	}
	return string(kept)
}
