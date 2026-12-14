package leetcode

import "strings"

// LeetCode #929 - Unique Email Addresses
//
// Dots in the local name are ignored, and anything after '+' is dropped, before the domain is kept.
func numUniqueEmails(emails []string) int {
	seen := map[string]struct{}{}
	for _, email := range emails {
		at := strings.IndexByte(email, '@')
		local := email[:at]
		var cleaned strings.Builder
		for i := 0; i < len(local); i++ {
			if local[i] == '+' {
				break
			}
			if local[i] == '.' {
				continue
			}
			cleaned.WriteByte(local[i])
		}
		cleaned.WriteString(email[at:])
		seen[cleaned.String()] = struct{}{}
	}
	return len(seen)
}
