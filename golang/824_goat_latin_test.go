package leetcode

import "testing"

func TestToGoatLatinExamples(t *testing.T) {
	got := toGoatLatin("I speak Goat Latin")
	want := "Imaa peaksmaaa oatGmaaaa atinLmaaaaa"
	if got != want {
		t.Fatalf("toGoatLatin() = %q, want %q", got, want)
	}
	got = toGoatLatin("The quick brown fox jumped over the lazy dog")
	want = "heTmaa uickqmaaa rownbmaaaa oxfmaaaaa umpedjmaaaaaa overmaaaaaaa hetmaaaaaaaa azylmaaaaaaaaa ogdmaaaaaaaaaa"
	if got != want {
		t.Fatalf("toGoatLatin() = %q, want %q", got, want)
	}
}
