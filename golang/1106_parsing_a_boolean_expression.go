package leetcode

// LeetCode #1106 - Parsing A Boolean Expression
//
// Nested operators are evaluated from the inside out, combining each parenthesized list with not, and, or.
func parseBoolExpr(expression string) bool {
	index := 0
	var parse func() bool
	parse = func() bool {
		token := expression[index]
		index++
		if token == 't' {
			return true
		}
		if token == 'f' {
			return false
		}
		index++
		if token == '!' {
			value := parse()
			index++
			return !value
		}
		value := parse()
		for expression[index] == ',' {
			index++
			next := parse()
			if token == '&' {
				value = value && next
				continue
			}
			value = value || next
		}
		index++
		return value
	}
	return parse()
}
