package leetcode

import "testing"

func TestFilterRestaurantsExamples(t *testing.T) {
	restaurants := [][]int{{1, 4, 1, 40, 10}, {2, 8, 0, 50, 5}, {3, 8, 1, 30, 4}, {4, 10, 0, 10, 3}, {5, 1, 1, 15, 1}}
	if got := filterRestaurants(restaurants, 1, 50, 10); !sameInts(got, []int{3, 1, 5}) {
		t.Fatalf("filterRestaurants() = %v, want [3 1 5]", got)
	}
	if got := filterRestaurants(restaurants, 0, 50, 10); !sameInts(got, []int{4, 3, 2, 1, 5}) {
		t.Fatalf("filterRestaurants() = %v, want [4 3 2 1 5]", got)
	}
	if got := filterRestaurants(restaurants, 0, 30, 3); !sameInts(got, []int{4, 5}) {
		t.Fatalf("filterRestaurants() = %v, want [4 5]", got)
	}
}
