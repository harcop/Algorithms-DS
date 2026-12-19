package leetcode

// LeetCode #1016 - Binary String With Substrings Representing 1 To N
//
// Every binary value that starts at a one is collected, and the string works only when 1 through n all appear.
func queryString(s string, n int) bool {
	if n > len(s)*(len(s)+1)/2 {
		return false
	}
	seen := make([]bool, n+1)
	for i := 0; i < len(s); i++ {
		if s[i] == '0' {
			continue
		}
		value := 0
		for j := i; j < len(s); j++ {
			value = value*2 + int(s[j]-'0')
			if value > n {
				break
			}
			seen[value] = true
		}
	}
	for value := 1; value <= n; value++ {
		if !seen[value] {
			return false
		}
	}
	return true
}
