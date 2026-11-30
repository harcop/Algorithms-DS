package leetcode

import (
	"math/bits"
	"strconv"
	"strings"
)

// LeetCode #751 - IP to CIDR
//
// Each block is the largest aligned power of two that still fits in the addresses left to cover.
func ipToCIDR(ip string, n int) []string {
	cur := parseIPv4(ip)
	var blocks []string
	for n > 0 {
		step := uint32(1 << 31)
		if cur != 0 {
			step = cur & -cur
		}
		for step > uint32(n) {
			step >>= 1
		}
		prefix := 32 - bits.TrailingZeros32(step)
		blocks = append(blocks, formatIPv4(cur)+"/"+strconv.Itoa(prefix))
		cur += step
		n -= int(step)
	}
	return blocks
}

func parseIPv4(ip string) uint32 {
	var value uint32
	part := 0
	for i := 0; i <= len(ip); i++ {
		if i == len(ip) || ip[i] == '.' {
			value = value<<8 | uint32(part)
			part = 0
			continue
		}
		part = part*10 + int(ip[i]-'0')
	}
	return value
}

func formatIPv4(value uint32) string {
	parts := [4]uint32{value >> 24, (value >> 16) & 255, (value >> 8) & 255, value & 255}
	var b strings.Builder
	for i, part := range parts {
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(strconv.Itoa(int(part)))
	}
	return b.String()
}
