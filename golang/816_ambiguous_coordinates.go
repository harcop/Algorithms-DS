package leetcode

// LeetCode #816 - Ambiguous Coordinates
//
// A comma splits the digits, and a dot is allowed where it leaves no extra leading or trailing zero.
func ambiguousCoordinates(s string) []string {
	digits := s[1 : len(s)-1]
	var out []string
	for split := 1; split < len(digits); split++ {
		for _, left := range coordinateParts(digits[:split]) {
			for _, right := range coordinateParts(digits[split:]) {
				out = append(out, "("+left+", "+right+")")
			}
		}
	}
	return out
}

func coordinateParts(s string) []string {
	var parts []string
	if s == "0" || s[0] != '0' {
		parts = append(parts, s)
	}
	for i := 1; i < len(s); i++ {
		whole, frac := s[:i], s[i:]
		if len(whole) > 1 && whole[0] == '0' {
			continue
		}
		if frac[len(frac)-1] == '0' {
			continue
		}
		parts = append(parts, whole+"."+frac)
	}
	return parts
}
