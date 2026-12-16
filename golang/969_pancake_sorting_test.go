package leetcode

import "testing"

func TestPancakeSortExamples(t *testing.T) {
	check := func(arr []int) {
		source := append([]int(nil), arr...)
		if !flipsSort(source, pancakeSort(arr)) {
			t.Fatalf("pancakeSort(%v) did not sort the array", source)
		}
	}
	check([]int{3, 2, 4, 1})
	check([]int{1, 2, 3})
}

func flipsSort(arr []int, flips []int) bool {
	for _, count := range flips {
		if count < 1 || count > len(arr) {
			return false
		}
		for left, right := 0, count-1; left < right; left, right = left+1, right-1 {
			arr[left], arr[right] = arr[right], arr[left]
		}
	}
	for i := 1; i < len(arr); i++ {
		if arr[i] < arr[i-1] {
			return false
		}
	}
	return true
}
