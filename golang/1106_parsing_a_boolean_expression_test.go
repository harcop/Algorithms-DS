package leetcode

import "testing"

func TestParseBoolExprExamples(t *testing.T) {
	if parseBoolExpr("&(|(f))") {
		t.Fatal("parseBoolExpr() = true, want false")
	}
	if !parseBoolExpr("|(f,f,f,t)") {
		t.Fatal("parseBoolExpr() = false, want true")
	}
	if !parseBoolExpr("!(&(f,t))") {
		t.Fatal("parseBoolExpr() = false, want true")
	}
}
