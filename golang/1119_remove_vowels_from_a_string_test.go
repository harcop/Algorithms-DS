package leetcode

import "testing"

func TestRemoveVowelsExamples(t *testing.T) {
	if got := removeVowels("leetcodeisacommunityforcoders"); got != "ltcdscmmntyfrcdrs" {
		t.Fatalf("removeVowels() = %q, want ltcdscmmntyfrcdrs", got)
	}
	if got := removeVowels("aeiou"); got != "" {
		t.Fatalf("removeVowels() = %q, want empty", got)
	}
}
