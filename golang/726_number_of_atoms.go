package leetcode

import (
	"sort"
	"strconv"
	"strings"
)

// LeetCode #726 - Number of Atoms
//
// A stack of counts handles nested groups, and a closing parenthesis multiplies the group just inside it.
func countOfAtoms(formula string) string {
	stack := []map[string]int{{}}
	for i := 0; i < len(formula); {
		switch formula[i] {
		case '(':
			stack = append(stack, map[string]int{})
			i++
		case ')':
			i++
			mult, next := formulaCount(formula, i)
			i = next
			group := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for atom, count := range group {
				stack[len(stack)-1][atom] += count * mult
			}
		default:
			start := i
			i++
			for i < len(formula) && formula[i] >= 'a' && formula[i] <= 'z' {
				i++
			}
			atom := formula[start:i]
			mult, next := formulaCount(formula, i)
			i = next
			stack[len(stack)-1][atom] += mult
		}
	}
	counts := stack[0]
	atoms := make([]string, 0, len(counts))
	for atom := range counts {
		atoms = append(atoms, atom)
	}
	sort.Strings(atoms)
	var b strings.Builder
	for _, atom := range atoms {
		b.WriteString(atom)
		if counts[atom] > 1 {
			b.WriteString(strconv.Itoa(counts[atom]))
		}
	}
	return b.String()
}

func formulaCount(formula string, i int) (int, int) {
	if i >= len(formula) || formula[i] < '0' || formula[i] > '9' {
		return 1, i
	}
	count := 0
	for i < len(formula) && formula[i] >= '0' && formula[i] <= '9' {
		count = count*10 + int(formula[i]-'0')
		i++
	}
	return count, i
}
