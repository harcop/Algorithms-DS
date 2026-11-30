package leetcode

import "sort"

// LeetCode #732 - My Calendar III
//
// Each start adds one active event and each end removes one, and the answer is the highest total seen.
type MyCalendarThree struct {
	delta map[int]int
}

func NewMyCalendarThree() *MyCalendarThree {
	return &MyCalendarThree{delta: map[int]int{}}
}

func (c *MyCalendarThree) Book(start, end int) int {
	c.delta[start]++
	c.delta[end]--
	times := make([]int, 0, len(c.delta))
	for time := range c.delta {
		times = append(times, time)
	}
	sort.Ints(times)
	active, best := 0, 0
	for _, time := range times {
		active += c.delta[time]
		best = max(best, active)
	}
	return best
}
