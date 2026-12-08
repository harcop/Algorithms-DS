package leetcode

// LeetCode #842 - Split Array into Fibonacci Sequence
//
// The digits are split so each number is the sum of the two before it, without a leading zero.
func splitIntoFibonacci(num string) []int {
	const maxInt32 = int64(1<<31 - 1)
	var seq []int
	var walk func(start int) bool
	walk = func(start int) bool {
		if start == len(num) {
			return len(seq) >= 3
		}
		limit := 10
		if num[start] == '0' {
			limit = 1
		}
		var value int64
		for length := 1; length <= limit && start+length <= len(num); length++ {
			value = value*10 + int64(num[start+length-1]-'0')
			if value > maxInt32 {
				break
			}
			if len(seq) >= 2 {
				sum := int64(seq[len(seq)-2]) + int64(seq[len(seq)-1])
				if value > sum {
					break
				}
				if value < sum {
					continue
				}
			}
			seq = append(seq, int(value))
			if walk(start + length) {
				return true
			}
			seq = seq[:len(seq)-1]
		}
		return false
	}
	if walk(0) {
		return seq
	}
	return nil
}
