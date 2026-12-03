package leetcode

// LeetCode #767 - Reorganize String
//
// The most common letter takes the even slots first, which keeps equal letters apart.
func reorganizeString(s string) string {
	var count [26]int
	most, freq := 0, 0
	for i := 0; i < len(s); i++ {
		count[s[i]-'a']++
		if count[s[i]-'a'] > freq {
			freq = count[s[i]-'a']
			most = int(s[i] - 'a')
		}
	}
	if freq > (len(s)+1)/2 {
		return ""
	}
	out := make([]byte, len(s))
	i := 0
	for c := 0; c < 26; c++ {
		letter := most
		if c > 0 {
			letter = c - 1
			if letter >= most {
				letter++
			}
		}
		for count[letter] > 0 {
			if i >= len(out) {
				i = 1
			}
			out[i] = byte('a' + letter)
			i += 2
			count[letter]--
		}
	}
	return string(out)
}
