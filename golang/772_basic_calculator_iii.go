package leetcode

// LeetCode #772 - Basic Calculator III
//
// LeetCode names this calculate; that name already belongs to the calculator with parentheses (#224).
// Parentheses group a sum, and * and / run before the next + or -.
func calculateIII(s string) int {
	i := 0
	var parseExpr func() int
	var parseFactor func() int
	var parsePrimary func() int
	parseExpr = func() int {
		left := parseFactor()
		for {
			skipSpaces(s, &i)
			if i >= len(s) || (s[i] != '+' && s[i] != '-') {
				return left
			}
			op := s[i]
			i++
			right := parseFactor()
			if op == '+' {
				left += right
				continue
			}
			left -= right
		}
	}
	parseFactor = func() int {
		left := parsePrimary()
		for {
			skipSpaces(s, &i)
			if i >= len(s) || (s[i] != '*' && s[i] != '/') {
				return left
			}
			op := s[i]
			i++
			right := parsePrimary()
			if op == '*' {
				left *= right
				continue
			}
			left /= right
		}
	}
	parsePrimary = func() int {
		skipSpaces(s, &i)
		if s[i] == '(' {
			i++
			value := parseExpr()
			skipSpaces(s, &i)
			i++
			return value
		}
		num := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			num = num*10 + int(s[i]-'0')
			i++
		}
		return num
	}
	return parseExpr()
}

func skipSpaces(s string, i *int) {
	for *i < len(s) && s[*i] == ' ' {
		*i++
	}
}
