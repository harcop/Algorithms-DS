package leetcode

import "testing"

func TestAsteroidCollisionExamples(t *testing.T) {
	if got := asteroidCollision([]int{5, 10, -5}); !sameInts(got, []int{5, 10}) {
		t.Fatalf("asteroidCollision() = %v, want [5 10]", got)
	}
	if got := asteroidCollision([]int{8, -8}); len(got) != 0 {
		t.Fatalf("asteroidCollision() = %v, want none", got)
	}
	if got := asteroidCollision([]int{10, 2, -5}); !sameInts(got, []int{10}) {
		t.Fatalf("asteroidCollision() = %v, want [10]", got)
	}
}
