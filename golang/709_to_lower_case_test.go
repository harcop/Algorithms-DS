package leetcode

import "testing"

func TestToLowerCaseExamples(t *testing.T) {
	if got := toLowerCase("Hello"); got != "hello" {
		t.Fatalf("toLowerCase(Hello) = %q, want hello", got)
	}
	if got := toLowerCase("here"); got != "here" {
		t.Fatalf("toLowerCase(here) = %q, want here", got)
	}
	if got := toLowerCase("LOVELY"); got != "lovely" {
		t.Fatalf("toLowerCase(LOVELY) = %q, want lovely", got)
	}
}
