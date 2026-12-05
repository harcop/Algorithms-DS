package leetcode

import "testing"

func TestExpressiveWordsExamples(t *testing.T) {
	got := expressiveWords("heeellooo", []string{"hello", "hi", "helo"})
	if got != 1 {
		t.Fatalf("expressiveWords() = %d, want 1", got)
	}
	got = expressiveWords("zzzzzyyyyy", []string{"zzyy", "zy", "zyy"})
	if got != 3 {
		t.Fatalf("expressiveWords() = %d, want 3", got)
	}
}
