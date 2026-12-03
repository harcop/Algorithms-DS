package leetcode

import "testing"

func TestPartitionLabelsExamples(t *testing.T) {
	got := partitionLabels("ababcbacadefegdehijhklij")
	want := []int{9, 7, 8}
	if !sameInts(got, want) {
		t.Fatalf("partitionLabels() = %v, want %v", got, want)
	}
	got = partitionLabels("eccbbbbdec")
	want = []int{10}
	if !sameInts(got, want) {
		t.Fatalf("partitionLabels() = %v, want %v", got, want)
	}
}
