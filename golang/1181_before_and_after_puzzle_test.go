package leetcode

import "testing"

func TestBeforeAndAfterPuzzlesExamples(t *testing.T) {
	cases := []struct {
		phrases []string
		want    []string
	}{
		{[]string{"writing code", "code rocks"}, []string{"writing code rocks"}},
		{
			[]string{"mission statement", "a quick bite to eat", "a chip off the old block", "chocolate bar", "mission impossible", "a man on a mission", "block party", "eat my words", "bar of soap"},
			[]string{"a chip off the old block party", "a man on a mission impossible", "a man on a mission statement", "a quick bite to eat my words", "chocolate bar of soap"},
		},
		{[]string{"a", "b", "a"}, []string{"a"}},
		{[]string{"ab ba", "ba ab", "ab ba"}, []string{"ab ba ab", "ba ab ba"}},
	}
	for _, c := range cases {
		if got := beforeAndAfterPuzzles(c.phrases); !sameOrderedStrings(got, c.want) {
			t.Fatalf("beforeAndAfterPuzzles(%v) = %v, want %v", c.phrases, got, c.want)
		}
	}
}
