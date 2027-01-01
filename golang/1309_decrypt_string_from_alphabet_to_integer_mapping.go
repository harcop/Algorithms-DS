package leetcode

// LeetCode #1309 - Decrypt String from Alphabet to Integer Mapping
//
// A two-digit code ending in # becomes one letter, and every remaining digit maps on its own.
func freqAlphabets(s string) string {
	answer := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		if i+2 < len(s) && s[i+2] == '#' {
			value := int(s[i]-'0')*10 + int(s[i+1]-'0')
			answer = append(answer, byte('a'+value-1))
			i += 3
			continue
		}
		answer = append(answer, s[i]-'1'+'a')
		i++
	}
	return string(answer)
}
