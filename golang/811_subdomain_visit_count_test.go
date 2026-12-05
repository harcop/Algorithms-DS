package leetcode

import "testing"

func TestSubdomainVisitsExamples(t *testing.T) {
	got := subdomainVisits([]string{"9001 discuss.leetcode.com"})
	want := []string{"9001 discuss.leetcode.com", "9001 leetcode.com", "9001 com"}
	if !sameStrings(got, want) {
		t.Fatalf("subdomainVisits() = %v, want %v", got, want)
	}
	got = subdomainVisits([]string{"900 google.mail.com", "50 yahoo.com", "1 intel.mail.com", "5 wiki.org"})
	want = []string{
		"901 mail.com",
		"50 yahoo.com",
		"900 google.mail.com",
		"5 wiki.org",
		"5 org",
		"1 intel.mail.com",
		"951 com",
	}
	if !sameStrings(got, want) {
		t.Fatalf("subdomainVisits() = %v, want %v", got, want)
	}
}
