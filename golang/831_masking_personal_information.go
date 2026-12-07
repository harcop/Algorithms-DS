package leetcode

import "strings"

// LeetCode #831 - Masking Personal Information
//
// An email keeps its first and last letters, and a phone number keeps its last four digits.
func maskPII(s string) string {
	if strings.Contains(s, "@") {
		s = strings.ToLower(s)
		at := strings.IndexByte(s, '@')
		return string(s[0]) + "*****" + string(s[at-1]) + s[at:]
	}
	digits := make([]byte, 0, 13)
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			digits = append(digits, s[i])
		}
	}
	local := "***-***-" + string(digits[len(digits)-4:])
	extra := len(digits) - 10
	if extra == 0 {
		return local
	}
	return "+" + strings.Repeat("*", extra) + "-" + local
}
