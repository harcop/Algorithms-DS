package leetcode

import "testing"

func TestCrackSafeExamples(t *testing.T) {
	if !passwordSequence(crackSafe(1, 2), 1, 2) {
		t.Fatalf("crackSafe(1, 2) missed a password")
	}
	if !passwordSequence(crackSafe(2, 2), 2, 2) {
		t.Fatalf("crackSafe(2, 2) missed a password")
	}
}

func passwordSequence(seq string, n, k int) bool {
	total := 1
	for i := 0; i < n; i++ {
		total *= k
	}
	if len(seq) != total+n-1 {
		return false
	}
	need := map[string]bool{}
	var build func(cur string)
	build = func(cur string) {
		if len(cur) == n {
			need[cur] = true
			return
		}
		for digit := 0; digit < k; digit++ {
			build(cur + string(byte('0'+digit)))
		}
	}
	build("")
	for i := 0; i+n <= len(seq); i++ {
		delete(need, seq[i:i+n])
	}
	return len(need) == 0
}
