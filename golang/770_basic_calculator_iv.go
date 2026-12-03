package leetcode

import (
	"sort"
	"strconv"
	"strings"
)

// LeetCode #770 - Basic Calculator IV
//
// Terms are polynomials: like variables multiply, and the result is sorted by degree.
func basicCalculatorIV(expression string, evalvars []string, evalints []int) []string {
	known := map[string]int{}
	for i, name := range evalvars {
		known[name] = evalints[i]
	}
	p := &polyParser{expr: expression, known: known}
	return formatPoly(p.parseExpr())
}

type polyParser struct {
	expr  string
	i     int
	known map[string]int
}

func (p *polyParser) skip() {
	for p.i < len(p.expr) && p.expr[p.i] == ' ' {
		p.i++
	}
}

func (p *polyParser) parseExpr() map[string]int {
	left := p.parseProduct()
	for {
		p.skip()
		if p.i >= len(p.expr) || (p.expr[p.i] != '+' && p.expr[p.i] != '-') {
			return left
		}
		sign := 1
		if p.expr[p.i] == '-' {
			sign = -1
		}
		p.i++
		addPoly(left, p.parseProduct(), sign)
	}
}

func (p *polyParser) parseProduct() map[string]int {
	left := p.parseFactor()
	for {
		p.skip()
		if p.i >= len(p.expr) || p.expr[p.i] != '*' {
			return left
		}
		p.i++
		left = mulPoly(left, p.parseFactor())
	}
}

func (p *polyParser) parseFactor() map[string]int {
	p.skip()
	if p.expr[p.i] == '(' {
		p.i++
		value := p.parseExpr()
		p.skip()
		p.i++
		return value
	}
	if p.expr[p.i] >= '0' && p.expr[p.i] <= '9' {
		n := 0
		for p.i < len(p.expr) && p.expr[p.i] >= '0' && p.expr[p.i] <= '9' {
			n = n*10 + int(p.expr[p.i]-'0')
			p.i++
		}
		if n == 0 {
			return map[string]int{}
		}
		return map[string]int{"": n}
	}
	start := p.i
	for p.i < len(p.expr) && p.expr[p.i] >= 'a' && p.expr[p.i] <= 'z' {
		p.i++
	}
	name := p.expr[start:p.i]
	if value, ok := p.known[name]; ok {
		if value == 0 {
			return map[string]int{}
		}
		return map[string]int{"": value}
	}
	return map[string]int{name: 1}
}

func addPoly(dst, src map[string]int, sign int) {
	for key, coeff := range src {
		dst[key] += sign * coeff
		if dst[key] == 0 {
			delete(dst, key)
		}
	}
}

func mulPoly(a, b map[string]int) map[string]int {
	out := map[string]int{}
	for ka, va := range a {
		for kb, vb := range b {
			key := combineVars(ka, kb)
			out[key] += va * vb
			if out[key] == 0 {
				delete(out, key)
			}
		}
	}
	return out
}

func combineVars(a, b string) string {
	var vars []string
	if a != "" {
		vars = append(vars, strings.Split(a, "*")...)
	}
	if b != "" {
		vars = append(vars, strings.Split(b, "*")...)
	}
	sort.Strings(vars)
	return strings.Join(vars, "*")
}

func formatPoly(terms map[string]int) []string {
	keys := make([]string, 0, len(terms))
	for key := range terms {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		di, dj := polyDegree(keys[i]), polyDegree(keys[j])
		if di != dj {
			return di > dj
		}
		return keys[i] < keys[j]
	})
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		coeff := strconv.Itoa(terms[key])
		if key == "" {
			out = append(out, coeff)
			continue
		}
		out = append(out, coeff+"*"+key)
	}
	return out
}

func polyDegree(vars string) int {
	if vars == "" {
		return 0
	}
	return strings.Count(vars, "*") + 1
}
