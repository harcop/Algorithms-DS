package leetcode

import "strings"

// LeetCode #800 - Similar RGB Color
//
// Each channel is replaced by the repeated hex digit nearest to it.
func similarRGB(color string) string {
	var b strings.Builder
	b.WriteByte('#')
	for i := 1; i < len(color); i += 2 {
		value := hexByte(color[i])*16 + hexByte(color[i+1])
		best, gap := 0, 1<<30
		for digit := 0; digit < 16; digit++ {
			candidate := digit*16 + digit
			delta := candidate - value
			if delta < 0 {
				delta = -delta
			}
			if delta < gap {
				gap = delta
				best = digit
			}
		}
		b.WriteByte(hexChar(best))
		b.WriteByte(hexChar(best))
	}
	return b.String()
}

func hexByte(c byte) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	return int(c-'a') + 10
}

func hexChar(digit int) byte {
	if digit < 10 {
		return byte('0' + digit)
	}
	return byte('a' + digit - 10)
}
