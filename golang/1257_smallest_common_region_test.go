package leetcode

import "testing"

func TestFindSmallestRegionExamples(t *testing.T) {
	regions := [][]string{
		{"Earth", "North America", "South America"},
		{"North America", "United States", "Canada"},
		{"United States", "New York", "Boston"},
		{"Canada", "Ontario", "Quebec"},
		{"South America", "Brazil"},
	}
	if got := findSmallestRegion(regions, "Quebec", "New York"); got != "North America" {
		t.Fatalf("findSmallestRegion() = %q, want North America", got)
	}
	if got := findSmallestRegion(regions, "Canada", "South America"); got != "Earth" {
		t.Fatalf("findSmallestRegion() = %q, want Earth", got)
	}
}
