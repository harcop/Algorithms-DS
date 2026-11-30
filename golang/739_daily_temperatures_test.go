package leetcode

import "testing"

func TestDailyTemperaturesExample(t *testing.T) {
	got := dailyTemperatures([]int{73, 74, 75, 71, 69, 72, 76, 73})
	want := []int{1, 1, 4, 2, 1, 1, 0, 0}
	if !sameInts(got, want) {
		t.Fatalf("dailyTemperatures() = %v, want %v", got, want)
	}
}
