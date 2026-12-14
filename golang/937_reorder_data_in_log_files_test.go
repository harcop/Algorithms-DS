package leetcode

import "testing"

func TestReorderLogFilesExample(t *testing.T) {
	logs := []string{"dig1 8 1 5 1", "let1 art can", "dig2 3 6", "let2 own kit dig", "let3 art zero"}
	got := reorderLogFiles(logs)
	want := []string{"let1 art can", "let3 art zero", "let2 own kit dig", "dig1 8 1 5 1", "dig2 3 6"}
	if len(got) != len(want) {
		t.Fatalf("reorderLogFiles() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("reorderLogFiles() = %v, want %v", got, want)
		}
	}
}
