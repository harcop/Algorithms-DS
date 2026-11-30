package leetcode

// LeetCode #736 - Parse Lisp Expression
//
// add and mult read two values, and let binds names in a fresh scope before its final value.
func evaluate(expression string) int {
	parser := &lispParser{expr: expression}
	return parser.parse(map[string]int{})
}

type lispParser struct {
	expr string
	i    int
}

func (p *lispParser) parse(scope map[string]int) int {
	if p.expr[p.i] != '(' {
		if p.expr[p.i] == '-' || (p.expr[p.i] >= '0' && p.expr[p.i] <= '9') {
			return p.number()
		}
		return scope[p.token()]
	}
	p.i++
	op := p.token()
	p.i++
	switch op {
	case "add", "mult":
		left := p.parse(scope)
		p.i++
		right := p.parse(scope)
		p.i++
		if op == "add" {
			return left + right
		}
		return left * right
	default:
		child := make(map[string]int, len(scope)+1)
		for name, value := range scope {
			child[name] = value
		}
		var value int
		for p.expr[p.i] != ')' {
			if p.expr[p.i] == '(' || p.expr[p.i] == '-' || (p.expr[p.i] >= '0' && p.expr[p.i] <= '9') {
				value = p.parse(child)
				break
			}
			name := p.token()
			if p.expr[p.i] == ')' {
				value = child[name]
				break
			}
			p.i++
			child[name] = p.parse(child)
			if p.expr[p.i] == ')' {
				value = child[name]
				break
			}
			if p.expr[p.i] == ' ' {
				p.i++
			}
		}
		p.i++
		return value
	}
}

func (p *lispParser) token() string {
	start := p.i
	for p.i < len(p.expr) && p.expr[p.i] != ' ' && p.expr[p.i] != ')' {
		p.i++
	}
	return p.expr[start:p.i]
}

func (p *lispParser) number() int {
	sign := 1
	if p.expr[p.i] == '-' {
		sign = -1
		p.i++
	}
	value := 0
	for p.i < len(p.expr) && p.expr[p.i] >= '0' && p.expr[p.i] <= '9' {
		value = value*10 + int(p.expr[p.i]-'0')
		p.i++
	}
	return sign * value
}
