package leetcode

import "testing"

func TestMaxDepthAfterSplitExamples(t *testing.T) {
	if got := maxDepthAfterSplit("(()())"); !validParenSplit("(()())", got) {
		t.Fatalf("maxDepthAfterSplit() = %v, want a valid split", got)
	}
	if got := maxDepthAfterSplit("()(())()"); !validParenSplit("()(())()", got) {
		t.Fatalf("maxDepthAfterSplit() = %v, want a valid split", got)
	}
}

func validParenSplit(seq string, answer []int) bool {
	if len(answer) != len(seq) {
		return false
	}
	groups := [2]string{}
	for i := 0; i < len(seq); i++ {
		if answer[i] != 0 && answer[i] != 1 {
			return false
		}
		groups[answer[i]] += string(seq[i])
	}
	limit := (parenDepth(seq) + 1) / 2
	return parenDepth(groups[0]) <= limit && parenDepth(groups[1]) <= limit && isValidParen(groups[0]) && isValidParen(groups[1])
}

func parenDepth(seq string) int {
	depth, best := 0, 0
	for i := 0; i < len(seq); i++ {
		if seq[i] == '(' {
			depth++
			best = max(best, depth)
			continue
		}
		depth--
	}
	return best
}

func isValidParen(seq string) bool {
	depth := 0
	for i := 0; i < len(seq); i++ {
		if seq[i] == '(' {
			depth++
			continue
		}
		depth--
		if depth < 0 {
			return false
		}
	}
	return depth == 0
}
