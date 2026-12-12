package leetcode

// LeetCode #901 - Online Stock Span
//
// Each price absorbs the shorter neighboring spans it is at least as large as.
type StockSpanner struct {
	stack []stockQuote
}

type stockQuote struct {
	price int
	span  int
}

func NewStockSpanner() StockSpanner {
	return StockSpanner{}
}

func (s *StockSpanner) Next(price int) int {
	span := 1
	for len(s.stack) > 0 && s.stack[len(s.stack)-1].price <= price {
		span += s.stack[len(s.stack)-1].span
		s.stack = s.stack[:len(s.stack)-1]
	}
	s.stack = append(s.stack, stockQuote{price: price, span: span})
	return span
}
