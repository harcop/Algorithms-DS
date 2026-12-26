package leetcode

import "testing"

func TestCountCharactersExamples(t *testing.T) {
	if got := countCharacters([]string{"cat", "bt", "hat", "tree"}, "atach"); got != 6 {
		t.Fatalf("countCharacters() = %d, want 6", got)
	}
	if got := countCharacters([]string{"hello", "world", "leetcode"}, "welldonehoneyr"); got != 10 {
		t.Fatalf("countCharacters() = %d, want 10", got)
	}
}
