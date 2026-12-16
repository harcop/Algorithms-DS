package leetcode

import "testing"

func TestSpellcheckerExample(t *testing.T) {
	wordlist := []string{"KiTe", "kite", "hare", "Hare"}
	queries := []string{"kite", "Kite", "KiTe", "Hare", "HARE", "Hear", "hear", "keti", "keet", "keto"}
	got := spellchecker(wordlist, queries)
	want := []string{"kite", "KiTe", "KiTe", "Hare", "hare", "", "", "KiTe", "", "KiTe"}
	if len(got) != len(want) {
		t.Fatalf("spellchecker() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("spellchecker() = %v, want %v", got, want)
		}
	}
}
