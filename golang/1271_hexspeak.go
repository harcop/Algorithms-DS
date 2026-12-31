package leetcode

import (
	"strconv"
	"strings"
)

// LeetCode #1271 - Hexspeak
//
// The number is written in uppercase hex, 0 and 1 become O and I, and any leftover digit makes the result invalid.
func toHexspeak(num string) string {
	value, _ := strconv.ParseUint(num, 10, 64)
	hex := strings.ToUpper(strconv.FormatUint(value, 16))
	hex = strings.ReplaceAll(hex, "0", "O")
	hex = strings.ReplaceAll(hex, "1", "I")
	for i := 0; i < len(hex); i++ {
		if hex[i] >= '0' && hex[i] <= '9' {
			return "ERROR"
		}
	}
	return hex
}
