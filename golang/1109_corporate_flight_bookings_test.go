package leetcode

import "testing"

func TestCorpFlightBookingsExamples(t *testing.T) {
	if got := corpFlightBookings([][]int{{1, 2, 10}, {2, 3, 20}, {2, 5, 25}}, 5); !sameInts(got, []int{10, 55, 45, 25, 25}) {
		t.Fatalf("corpFlightBookings() = %v, want [10 55 45 25 25]", got)
	}
	if got := corpFlightBookings([][]int{{1, 2, 10}, {2, 2, 15}}, 2); !sameInts(got, []int{10, 25}) {
		t.Fatalf("corpFlightBookings() = %v, want [10 25]", got)
	}
}
