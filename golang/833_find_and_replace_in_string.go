package leetcode

import (
	"sort"
	"strings"
)

// LeetCode #833 - Find And Replace in String
//
// A source is replaced only when it actually occurs at its index, from left to right.
func findReplaceString(s string, indices []int, sources []string, targets []string) string {
	order := make([]int, len(indices))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return indices[order[i]] < indices[order[j]] })
	var b strings.Builder
	prev := 0
	for _, i := range order {
		idx := indices[i]
		if idx+len(sources[i]) > len(s) || s[idx:idx+len(sources[i])] != sources[i] {
			continue
		}
		b.WriteString(s[prev:idx])
		b.WriteString(targets[i])
		prev = idx + len(sources[i])
	}
	b.WriteString(s[prev:])
	return b.String()
}
