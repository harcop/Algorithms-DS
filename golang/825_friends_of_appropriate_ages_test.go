package leetcode

import "testing"

func TestNumFriendRequestsExamples(t *testing.T) {
	if got := numFriendRequests([]int{16, 16}); got != 2 {
		t.Fatalf("numFriendRequests() = %d, want 2", got)
	}
	if got := numFriendRequests([]int{16, 17, 18}); got != 2 {
		t.Fatalf("numFriendRequests() = %d, want 2", got)
	}
	if got := numFriendRequests([]int{20, 30, 100, 110, 120}); got != 3 {
		t.Fatalf("numFriendRequests() = %d, want 3", got)
	}
}
