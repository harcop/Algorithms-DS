package leetcode

import "testing"

func TestOrderlyQueueExamples(t *testing.T) {
	if got := orderlyQueue("cba", 1); got != "acb" {
		t.Fatalf("orderlyQueue() = %q, want acb", got)
	}
	if got := orderlyQueue("baaca", 3); got != "aaabc" {
		t.Fatalf("orderlyQueue() = %q, want aaabc", got)
	}
}
