package leetcode

import "testing"

func TestFindCheapestPriceExamples(t *testing.T) {
	flights := [][]int{{0, 1, 100}, {1, 2, 100}, {2, 0, 100}, {1, 3, 600}, {2, 3, 200}}
	if got := findCheapestPrice(4, flights, 0, 3, 1); got != 700 {
		t.Fatalf("findCheapestPrice() = %d, want 700", got)
	}
	if got := findCheapestPrice(4, flights, 0, 3, 2); got != 400 {
		t.Fatalf("findCheapestPrice() = %d, want 400", got)
	}
	flights = [][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}
	if got := findCheapestPrice(3, flights, 0, 2, 1); got != 200 {
		t.Fatalf("findCheapestPrice() = %d, want 200", got)
	}
	if got := findCheapestPrice(3, flights, 0, 2, 0); got != 500 {
		t.Fatalf("findCheapestPrice() = %d, want 500", got)
	}
}
