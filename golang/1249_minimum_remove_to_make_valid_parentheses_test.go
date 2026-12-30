package leetcode

import "testing"

func validParenthesesResult(original, got string) bool {
	balance, lettersGot, lettersWant := 0, []byte{}, []byte{}
	for i := 0; i < len(got); i++ {
		switch got[i] {
		case '(':
			balance++
		case ')':
			balance--
			if balance < 0 {
				return false
			}
		default:
			lettersGot = append(lettersGot, got[i])
		}
	}
	if balance != 0 {
		return false
	}
	for i := 0; i < len(original); i++ {
		if original[i] != '(' && original[i] != ')' {
			lettersWant = append(lettersWant, original[i])
		}
	}
	if string(lettersGot) != string(lettersWant) {
		return false
	}
	removed := len(original) - len(got)
	return removed >= 0
}

func TestMinRemoveToMakeValidExamples(t *testing.T) {
	cases := []string{"lee(t(c)o)de)", "a)b(c)d", "))(("}
	for _, s := range cases {
		got := minRemoveToMakeValid(s)
		if !validParenthesesResult(s, got) {
			t.Fatalf("minRemoveToMakeValid(%q) = %q", s, got)
		}
	}
	if got := minRemoveToMakeValid("))(("); got != "" {
		t.Fatalf("minRemoveToMakeValid(%q) = %q, want empty", "))((", got)
	}
}
