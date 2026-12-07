package leetcode

import "testing"

func TestMaskPIIExamples(t *testing.T) {
	if got := maskPII("LeetCode@LeetCode.com"); got != "l*****e@leetcode.com" {
		t.Fatalf("maskPII() = %q, want l*****e@leetcode.com", got)
	}
	if got := maskPII("AB@qq.com"); got != "a*****b@qq.com" {
		t.Fatalf("maskPII() = %q, want a*****b@qq.com", got)
	}
	if got := maskPII("1(234)567-890"); got != "***-***-7890" {
		t.Fatalf("maskPII() = %q, want ***-***-7890", got)
	}
}
