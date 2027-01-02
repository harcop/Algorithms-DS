package leetcode

import (
	"strconv"
	"strings"
	"testing"
)

func TestGetNoZeroIntegersExamples(t *testing.T) {
	for _, n := range []int{2, 11, 19, 139} {
		got := getNoZeroIntegers(n)
		if !validNoZeroPair(got, n) {
			t.Fatalf("getNoZeroIntegers(%d) = %v, want two no-zero integers that sum to %d", n, got, n)
		}
	}
}

func validNoZeroPair(pair []int, n int) bool {
	if len(pair) != 2 || pair[0]+pair[1] != n {
		return false
	}
	for _, value := range pair {
		if value <= 0 || strings.Contains(strconv.Itoa(value), "0") {
			return false
		}
	}
	return true
}
