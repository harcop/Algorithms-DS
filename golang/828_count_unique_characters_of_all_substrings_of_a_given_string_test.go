package leetcode

import "testing"

func TestUniqueLetterStringExamples(t *testing.T) {
	if got := uniqueLetterString("ABC"); got != 10 {
		t.Fatalf("uniqueLetterString(ABC) = %d, want 10", got)
	}
	if got := uniqueLetterString("ABA"); got != 8 {
		t.Fatalf("uniqueLetterString(ABA) = %d, want 8", got)
	}
	if got := uniqueLetterString("LEETCODE"); got != 92 {
		t.Fatalf("uniqueLetterString(LEETCODE) = %d, want 92", got)
	}
}
