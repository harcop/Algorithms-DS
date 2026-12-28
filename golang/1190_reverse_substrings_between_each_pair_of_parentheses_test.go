package leetcode

import "testing"

func TestReverseParenthesesExamples(t *testing.T) {
	cases := map[string]string{"(abcd)": "dcba", "(u(love)i)": "iloveu", "(ed(et(oc))el)": "leetcode"}
	for input, want := range cases {
		if got := reverseParentheses(input); got != want {
			t.Fatalf("reverseParentheses(%q) = %q, want %q", input, got, want)
		}
	}
}
