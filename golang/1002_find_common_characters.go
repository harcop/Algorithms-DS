package leetcode

// LeetCode #1002 - Find Common Characters
//
// A letter is kept as many times as the word that uses it least often.
func commonChars(words []string) []string {
	shared := [26]int{}
	for i := range shared {
		shared[i] = len(words[0])
	}
	for _, word := range words {
		count := [26]int{}
		for i := 0; i < len(word); i++ {
			count[word[i]-'a']++
		}
		for letter := 0; letter < 26; letter++ {
			if count[letter] < shared[letter] {
				shared[letter] = count[letter]
			}
		}
	}
	common := []string{}
	for letter := 0; letter < 26; letter++ {
		for n := 0; n < shared[letter]; n++ {
			common = append(common, string(byte('a'+letter)))
		}
	}
	return common
}
