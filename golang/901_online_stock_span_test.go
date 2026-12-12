package leetcode

import "testing"

func TestStockSpannerExample(t *testing.T) {
	spanner := NewStockSpanner()
	got := []int{
		spanner.Next(100),
		spanner.Next(80),
		spanner.Next(60),
		spanner.Next(70),
		spanner.Next(60),
		spanner.Next(75),
		spanner.Next(85),
	}
	want := []int{1, 1, 1, 2, 1, 4, 6}
	if !sameInts(got, want) {
		t.Fatalf("StockSpanner = %v, want %v", got, want)
	}
}
