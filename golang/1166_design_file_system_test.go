package leetcode

import "testing"

func TestPathFileSystemExamples(t *testing.T) {
	first := NewPathFileSystem()
	if !first.CreatePath("/a", 1) {
		t.Fatal("CreatePath(/a) = false, want true")
	}
	if got := first.Get("/a"); got != 1 {
		t.Fatalf("Get(/a) = %d, want 1", got)
	}

	second := NewPathFileSystem()
	if !second.CreatePath("/leet", 1) {
		t.Fatal("CreatePath(/leet) = false, want true")
	}
	if !second.CreatePath("/leet/code", 2) {
		t.Fatal("CreatePath(/leet/code) = false, want true")
	}
	if got := second.Get("/leet/code"); got != 2 {
		t.Fatalf("Get(/leet/code) = %d, want 2", got)
	}
	if second.CreatePath("/c/d", 1) {
		t.Fatal("CreatePath(/c/d) = true, want false")
	}
	if got := second.Get("/c"); got != -1 {
		t.Fatalf("Get(/c) = %d, want -1", got)
	}
}
