package leetcode

import "testing"

func TestPalindromePartitionExamples(t *testing.T) {
	if got := palindromePartition("abc", 2); got != 1 {
		t.Fatalf("palindromePartition(abc, 2) = %d, want 1", got)
	}
	if got := palindromePartition("aabbc", 3); got != 0 {
		t.Fatalf("palindromePartition(aabbc, 3) = %d, want 0", got)
	}
	if got := palindromePartition("leetcode", 8); got != 0 {
		t.Fatalf("palindromePartition(leetcode, 8) = %d, want 0", got)
	}
}
