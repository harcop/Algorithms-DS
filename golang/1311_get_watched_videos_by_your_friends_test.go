package leetcode

import "testing"

func TestWatchedVideosByFriendsExamples(t *testing.T) {
	videos := [][]string{{"A", "B"}, {"C"}, {"B", "C"}, {"D"}}
	friends := [][]int{{1, 2}, {0, 3}, {0, 3}, {1, 2}}
	if got := watchedVideosByFriends(videos, friends, 0, 1); !sameOrderedStrings(got, []string{"B", "C"}) {
		t.Fatalf("watchedVideosByFriends() = %v, want [B C]", got)
	}
	if got := watchedVideosByFriends(videos, friends, 0, 2); !sameOrderedStrings(got, []string{"D"}) {
		t.Fatalf("watchedVideosByFriends() = %v, want [D]", got)
	}
}
