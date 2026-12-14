package leetcode

import "testing"

func TestNumUniqueEmailsExample(t *testing.T) {
	emails := []string{
		"test.email+alex@leetcode.com",
		"test.e.mail+bob.cathy@leetcode.com",
		"testemail+david@lee.tcode.com",
	}
	if got := numUniqueEmails(emails); got != 2 {
		t.Fatalf("numUniqueEmails() = %d, want 2", got)
	}
}
