package leetcode

import "testing"

func TestReverseOnlyLettersExamples(t *testing.T) {
	if got := reverseOnlyLetters("ab-cd"); got != "dc-ba" {
		t.Fatalf("reverseOnlyLetters() = %q, want %q", got, "dc-ba")
	}
	if got := reverseOnlyLetters("a-bC-dEf-ghIj"); got != "j-Ih-gfE-dCba" {
		t.Fatalf("reverseOnlyLetters() = %q, want %q", got, "j-Ih-gfE-dCba")
	}
	if got := reverseOnlyLetters("Test1ng-Leet=code-Q!"); got != "Qedo1ct-eeLg=ntse-T!" {
		t.Fatalf("reverseOnlyLetters() = %q, want %q", got, "Qedo1ct-eeLg=ntse-T!")
	}
}
