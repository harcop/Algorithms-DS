package leetcode

import "testing"

func TestEmployeeFreeTimeExamples(t *testing.T) {
	schedule := [][][]int{{{1, 2}, {5, 6}}, {{1, 3}}, {{4, 10}}}
	got := employeeFreeTime(schedule)
	want := [][]int{{3, 4}}
	if !sameMatrix(got, want) {
		t.Fatalf("employeeFreeTime() = %v, want %v", got, want)
	}
	schedule = [][][]int{{{1, 3}, {6, 7}}, {{2, 4}}, {{2, 5}, {9, 12}}}
	got = employeeFreeTime(schedule)
	want = [][]int{{5, 6}, {7, 9}}
	if !sameMatrix(got, want) {
		t.Fatalf("employeeFreeTime() = %v, want %v", got, want)
	}
}
