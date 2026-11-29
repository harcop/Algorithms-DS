package leetcode

// LeetCode #716 - Max Stack
//
// The stack keeps insertion order, and popMax removes the latest copy of the largest value.
type MaxStack struct {
	vals []int
}

func NewMaxStack() *MaxStack {
	return &MaxStack{}
}

func (s *MaxStack) Push(x int) { s.vals = append(s.vals, x) }

func (s *MaxStack) Pop() int {
	last := len(s.vals) - 1
	value := s.vals[last]
	s.vals = s.vals[:last]
	return value
}

func (s *MaxStack) Top() int { return s.vals[len(s.vals)-1] }

func (s *MaxStack) PeekMax() int {
	best := s.vals[0]
	for _, value := range s.vals[1:] {
		best = max(best, value)
	}
	return best
}

func (s *MaxStack) PopMax() int {
	best := 0
	for i := range s.vals {
		if s.vals[i] >= s.vals[best] {
			best = i
		}
	}
	value := s.vals[best]
	s.vals = append(s.vals[:best], s.vals[best+1:]...)
	return value
}
