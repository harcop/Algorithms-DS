package leetcode

// LeetCode #923 - 3Sum With Multiplicity
//
// Values only run to 100, so each triple of values contributes its combination count.
func threeSumMulti(nums []int, target int) int {
	const mod = int64(1_000_000_007)
	var count [101]int64
	for _, value := range nums {
		count[value]++
	}
	ways := int64(0)
	for i := 0; i <= 100; i++ {
		for j := i; j <= 100; j++ {
			k := target - i - j
			if k < j || k > 100 {
				continue
			}
			switch {
			case i == j && j == k:
				ways = (ways + count[i]*(count[i]-1)*(count[i]-2)/6) % mod
			case i == j:
				ways = (ways + count[i]*(count[i]-1)/2*count[k]) % mod
			case j == k:
				ways = (ways + count[i]*count[j]*(count[j]-1)/2) % mod
			default:
				ways = (ways + count[i]*count[j]*count[k]) % mod
			}
		}
	}
	return int(ways)
}
