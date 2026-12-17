package leetcode

// LeetCode #990 - Satisfiability of Equality Equations
//
// Equal letters are joined into one group, and an inequality inside that group is a contradiction.
func equationsPossible(equations []string) bool {
	parent := make([]int, 26)
	for letter := range parent {
		parent[letter] = letter
	}
	var find func(int) int
	find = func(letter int) int {
		if parent[letter] != letter {
			parent[letter] = find(parent[letter])
		}
		return parent[letter]
	}
	for _, equation := range equations {
		if equation[1] == '=' {
			parent[find(int(equation[0]-'a'))] = find(int(equation[3] - 'a'))
		}
	}
	for _, equation := range equations {
		if equation[1] == '!' && find(int(equation[0]-'a')) == find(int(equation[3]-'a')) {
			return false
		}
	}
	return true
}
