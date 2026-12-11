package leetcode

// LeetCode #895 - Maximum Frequency Stack
//
// Each frequency keeps its own stack, and a pop takes the latest value from the highest frequency.
type FreqStack struct {
	freq    map[int]int
	buckets map[int][]int
	maxFreq int
}

func NewFreqStack() FreqStack {
	return FreqStack{
		freq:    map[int]int{},
		buckets: map[int][]int{},
	}
}

func (stack *FreqStack) Push(val int) {
	stack.freq[val]++
	count := stack.freq[val]
	stack.buckets[count] = append(stack.buckets[count], val)
	stack.maxFreq = max(stack.maxFreq, count)
}

func (stack *FreqStack) Pop() int {
	bucket := stack.buckets[stack.maxFreq]
	val := bucket[len(bucket)-1]
	stack.buckets[stack.maxFreq] = bucket[:len(bucket)-1]
	if len(stack.buckets[stack.maxFreq]) == 0 {
		stack.maxFreq--
	}
	stack.freq[val]--
	return val
}
