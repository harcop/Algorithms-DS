package leetcode

import (
	"sort"
	"strings"
	"testing"
)

func TestAccountsMergeExample(t *testing.T) {
	accounts := [][]string{
		{"John", "johnsmith@mail.com", "john_newyork@mail.com"},
		{"John", "johnsmith@mail.com", "john00@mail.com"},
		{"Mary", "mary@mail.com"},
		{"John", "johnnybravo@mail.com"},
	}
	got := normalizeAccounts(accountsMerge(accounts))
	want := normalizeAccounts([][]string{
		{"John", "john00@mail.com", "john_newyork@mail.com", "johnsmith@mail.com"},
		{"Mary", "mary@mail.com"},
		{"John", "johnnybravo@mail.com"},
	})
	if len(got) != len(want) {
		t.Fatalf("accountsMerge() = %v, want %v", got, want)
	}
	for i := range want {
		if !sameStrings(got[i], want[i]) {
			t.Fatalf("accountsMerge() = %v, want %v", got, want)
		}
	}
}

func normalizeAccounts(accounts [][]string) [][]string {
	out := make([][]string, len(accounts))
	for i, account := range accounts {
		out[i] = append([]string(nil), account...)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.Join(out[i], ",") < strings.Join(out[j], ",")
	})
	return out
}
