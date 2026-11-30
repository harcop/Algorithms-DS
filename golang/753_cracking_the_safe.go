package leetcode

import "strings"

// LeetCode #753 - Cracking the Safe
//
// An Euler path over the overlapping passwords spells one shortest sequence that contains them all.
func crackSafe(n int, k int) string {
	seen := map[string]bool{}
	var seq []byte
	var walk func(node string)
	walk = func(node string) {
		for digit := 0; digit < k; digit++ {
			mark := byte('0' + digit)
			edge := node + string(mark)
			if seen[edge] {
				continue
			}
			seen[edge] = true
			next := ""
			if n > 1 {
				next = edge[1:]
			}
			walk(next)
			seq = append(seq, mark)
		}
	}
	start := strings.Repeat("0", n-1)
	walk(start)
	for i, j := 0, len(seq)-1; i < j; i, j = i+1, j-1 {
		seq[i], seq[j] = seq[j], seq[i]
	}
	return start + string(seq)
}
