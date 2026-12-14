package leetcode

import "testing"

func TestBeautifulArrayExamples(t *testing.T) {
	for _, n := range []int{4, 5} {
		got := beautifulArray(n)
		if !isBeautiful(got, n) {
			t.Fatalf("beautifulArray(%d) = %v, which is not beautiful", n, got)
		}
	}
}

func isBeautiful(nums []int, n int) bool {
	if len(nums) != n {
		return false
	}
	seen := make([]bool, n+1)
	for _, value := range nums {
		if value < 1 || value > n || seen[value] {
			return false
		}
		seen[value] = true
	}
	for j := 0; j < n; j++ {
		for i := 0; i < j; i++ {
			sum := nums[i] + nums[j]
			if sum%2 != 0 {
				continue
			}
			for k := i + 1; k < j; k++ {
				if nums[k]*2 == sum {
					return false
				}
			}
		}
	}
	return true
}
