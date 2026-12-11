package leetcode

// LeetCode #900 - RLE Iterator
//
// Counts are spent from the front of the encoding until n values have been exhausted.
type RLEIterator struct {
	encoding []int
	index    int
}

func NewRLEIterator(encoding []int) RLEIterator {
	return RLEIterator{encoding: append([]int(nil), encoding...)}
}

func (it *RLEIterator) Next(n int) int {
	for it.index < len(it.encoding) {
		if it.encoding[it.index] >= n {
			it.encoding[it.index] -= n
			return it.encoding[it.index+1]
		}
		n -= it.encoding[it.index]
		it.index += 2
	}
	return -1
}
