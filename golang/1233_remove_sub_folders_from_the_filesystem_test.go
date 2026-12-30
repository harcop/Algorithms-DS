package leetcode

import "testing"

func TestRemoveSubfoldersExamples(t *testing.T) {
	got := removeSubfolders([]string{"/a", "/a/b", "/c/d", "/c/d/e", "/c/f"})
	if !sameStrings(got, []string{"/a", "/c/d", "/c/f"}) {
		t.Fatalf("removeSubfolders() = %v", got)
	}
	got = removeSubfolders([]string{"/a", "/a/b/c", "/a/b/d"})
	if !sameStrings(got, []string{"/a"}) {
		t.Fatalf("removeSubfolders() = %v, want [/a]", got)
	}
	got = removeSubfolders([]string{"/a/b/c", "/a/b/ca", "/a/b/d"})
	if !sameStrings(got, []string{"/a/b/c", "/a/b/ca", "/a/b/d"}) {
		t.Fatalf("removeSubfolders() = %v", got)
	}
}
