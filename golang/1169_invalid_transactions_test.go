package leetcode

import "testing"

func TestInvalidTransactionsExamples(t *testing.T) {
	got := invalidTransactions([]string{"alice,20,800,mtv", "alice,50,100,beijing"})
	want := []string{"alice,20,800,mtv", "alice,50,100,beijing"}
	if !sameStrings(got, want) {
		t.Fatalf("invalidTransactions() = %v, want %v", got, want)
	}
	got = invalidTransactions([]string{"alice,20,800,mtv", "alice,50,1200,mtv"})
	want = []string{"alice,50,1200,mtv"}
	if !sameStrings(got, want) {
		t.Fatalf("invalidTransactions() = %v, want %v", got, want)
	}
	got = invalidTransactions([]string{"alice,20,800,mtv", "bob,50,1200,mtv"})
	want = []string{"bob,50,1200,mtv"}
	if !sameStrings(got, want) {
		t.Fatalf("invalidTransactions() = %v, want %v", got, want)
	}
}
