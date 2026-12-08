package leetcode

// LeetCode #844 - Backspace String Compare
//
// A hash removes the character before it, and the two typed results are compared.
func backspaceCompare(s string, t string) bool {
	return typedText(s) == typedText(t)
}

func typedText(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '#' {
			if len(out) > 0 {
				out = out[:len(out)-1]
			}
			continue
		}
		out = append(out, s[i])
	}
	return string(out)
}
