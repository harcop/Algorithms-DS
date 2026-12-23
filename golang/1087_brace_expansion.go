package leetcode

import "sort"

// LeetCode #1087 - Brace Expansion
//
// The pattern is split into option groups, and every combination of one letter from each group is formed and sorted.
func expand(s string) []string {
	groups := [][]byte{}
	for i := 0; i < len(s); {
		if s[i] != '{' {
			groups = append(groups, []byte{s[i]})
			i++
			continue
		}
		j := i + 1
		options := []byte{}
		for s[j] != '}' {
			if s[j] != ',' {
				options = append(options, s[j])
			}
			j++
		}
		groups = append(groups, options)
		i = j + 1
	}
	words := []string{}
	var build func(int, []byte)
	build = func(index int, current []byte) {
		if index == len(groups) {
			words = append(words, string(current))
			return
		}
		for _, letter := range groups[index] {
			build(index+1, append(current, letter))
		}
	}
	build(0, nil)
	sort.Strings(words)
	return words
}
