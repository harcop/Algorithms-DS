package leetcode

// LeetCode #729 - My Calendar I
//
// A booking is kept only when its half-open interval misses every event already stored.
type MyCalendar struct {
	events [][2]int
}

func NewMyCalendar() *MyCalendar {
	return &MyCalendar{}
}

func (c *MyCalendar) Book(start, end int) bool {
	for _, event := range c.events {
		if start < event[1] && event[0] < end {
			return false
		}
	}
	c.events = append(c.events, [2]int{start, end})
	return true
}
