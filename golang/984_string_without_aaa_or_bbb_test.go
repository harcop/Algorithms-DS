package leetcode

import "testing"

func TestStrWithout3a3bExamples(t *testing.T) {
	if got := strWithout3a3b(1, 2); !avoidsTripleRun(got, 1, 2) {
		t.Fatalf("strWithout3a3b(1, 2) = %q, want a valid string", got)
	}
	if got := strWithout3a3b(4, 1); !avoidsTripleRun(got, 4, 1) {
		t.Fatalf("strWithout3a3b(4, 1) = %q, want a valid string", got)
	}
}

func avoidsTripleRun(word string, a int, b int) bool {
	countA, countB, run := 0, 0, 0
	var previous byte
	for i := 0; i < len(word); i++ {
		switch word[i] {
		case 'a':
			countA++
		case 'b':
			countB++
		default:
			return false
		}
		if i > 0 && word[i] == previous {
			run++
		} else {
			run = 1
		}
		if run == 3 {
			return false
		}
		previous = word[i]
	}
	return countA == a && countB == b
}
