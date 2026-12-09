package leetcode

import "testing"

func TestShortestPathAllKeysExamples(t *testing.T) {
	if got := shortestPathAllKeys([]string{"@.a..", "###.#", "b.A.B"}); got != 8 {
		t.Fatalf("shortestPathAllKeys() = %d, want 8", got)
	}
	if got := shortestPathAllKeys([]string{"@..aA", "..B#.", "....b"}); got != 6 {
		t.Fatalf("shortestPathAllKeys() = %d, want 6", got)
	}
	if got := shortestPathAllKeys([]string{"@Aa"}); got != -1 {
		t.Fatalf("shortestPathAllKeys() = %d, want -1", got)
	}
}
