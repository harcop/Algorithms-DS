package leetcode

import "testing"

func TestSnapshotArrayExample(t *testing.T) {
	snapshot := NewSnapshotArray(3)
	snapshot.Set(0, 5)
	if got := snapshot.Snap(); got != 0 {
		t.Fatalf("Snap() = %d, want 0", got)
	}
	snapshot.Set(0, 6)
	if got := snapshot.Get(0, 0); got != 5 {
		t.Fatalf("Get(0, 0) = %d, want 5", got)
	}
}
