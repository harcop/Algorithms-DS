package leetcode

import "testing"

func TestMyCalendarExample(t *testing.T) {
	calendar := NewMyCalendar()
	if !calendar.Book(10, 20) || calendar.Book(15, 25) || !calendar.Book(20, 30) {
		t.Fatal("Book did not accept [10,20) and [20,30) while rejecting [15,25)")
	}
}
