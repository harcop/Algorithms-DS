package leetcode

import "testing"

func TestRemoveCommentsExamples(t *testing.T) {
	source := []string{
		"/*Test program */",
		"int main()",
		"{ ",
		"  // variable declaration ",
		"int a, b, c;",
		"/* This is a test",
		"   multiline  ",
		"   comment for ",
		"   testing */",
		"a = b + c;",
		"}",
	}
	got := removeComments(source)
	want := []string{"int main()", "{ ", "  ", "int a, b, c;", "a = b + c;", "}"}
	if !sameStrings(got, want) {
		t.Fatalf("removeComments() = %v, want %v", got, want)
	}
	got = removeComments([]string{"a/*comment", "line", "more_comment*/b"})
	if !sameStrings(got, []string{"ab"}) {
		t.Fatalf("removeComments() = %v, want [ab]", got)
	}
}
