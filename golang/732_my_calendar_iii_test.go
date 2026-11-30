package leetcode

import "testing"

func TestMyCalendarThreeExample(t *testing.T) {
	calendar := NewMyCalendarThree()
	got := []int{
		calendar.Book(10, 20),
		calendar.Book(50, 60),
		calendar.Book(10, 40),
		calendar.Book(5, 15),
		calendar.Book(5, 10),
		calendar.Book(25, 55),
	}
	want := []int{1, 1, 2, 3, 3, 3}
	if !sameInts(got, want) {
		t.Fatalf("Book results = %v, want %v", got, want)
	}
}
