package leetcode

import "testing"

func TestSimilarRGBExample(t *testing.T) {
	if got := similarRGB("#09f166"); got != "#11ee66" {
		t.Fatalf("similarRGB() = %q, want #11ee66", got)
	}
}
