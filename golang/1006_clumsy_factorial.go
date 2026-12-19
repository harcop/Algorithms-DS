package leetcode

// LeetCode #1006 - Clumsy Factorial
//
// Multiplication and division fold into the current term, and addition and subtraction start a new signed term.
func clumsy(n int) int {
	terms := []int{n}
	operation := 0
	for value := n - 1; value > 0; value-- {
		switch operation % 4 {
		case 0:
			terms[len(terms)-1] *= value
		case 1:
			terms[len(terms)-1] /= value
		case 2:
			terms = append(terms, value)
		case 3:
			terms = append(terms, -value)
		}
		operation++
	}
	sum := 0
	for _, term := range terms {
		sum += term
	}
	return sum
}
