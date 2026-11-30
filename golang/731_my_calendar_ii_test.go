package leetcode

import "testing"

func TestMyCalendarTwoExample(t *testing.T) {
	calendar := NewMyCalendarTwo()
	accepted := []bool{
		calendar.Book(10, 20),
		calendar.Book(50, 60),
		calendar.Book(10, 40),
		calendar.Book(5, 15),
		calendar.Book(5, 10),
		calendar.Book(25, 55),
	}
	want := []bool{true, true, true, false, true, true}
	for i := range want {
		if accepted[i] != want[i] {
			t.Fatalf("booking %d = %v, want %v", i, accepted[i], want[i])
		}
	}
}
