package leetcode

import "strconv"

// LeetCode #1256 - Encode Number
//
// The encodings are the binary strings in order, which is the bits of num + 1 after the leading one is dropped.
func encodeNumber(num int) string {
	bits := strconv.FormatInt(int64(num)+1, 2)
	return bits[1:]
}
