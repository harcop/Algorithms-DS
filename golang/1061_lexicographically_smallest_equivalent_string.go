package leetcode

// LeetCode #1061 - Lexicographically Smallest Equivalent String
//
// Equivalent letters are unioned toward the smaller letter, and each character of the base string is rewritten as its smallest equivalent.
func smallestEquivalentString(s1 string, s2 string, baseStr string) string {
	parent := make([]byte, 26)
	for i := range parent {
		parent[i] = byte(i)
	}
	var find func(byte) byte
	find = func(letter byte) byte {
		if parent[letter] != letter {
			parent[letter] = find(parent[letter])
		}
		return parent[letter]
	}
	union := func(a, b byte) {
		rootA, rootB := find(a), find(b)
		if rootA == rootB {
			return
		}
		if rootA < rootB {
			parent[rootB] = rootA
			return
		}
		parent[rootA] = rootB
	}
	for i := 0; i < len(s1); i++ {
		union(s1[i]-'a', s2[i]-'a')
	}
	answer := make([]byte, len(baseStr))
	for i := 0; i < len(baseStr); i++ {
		answer[i] = find(baseStr[i]-'a') + 'a'
	}
	return string(answer)
}
