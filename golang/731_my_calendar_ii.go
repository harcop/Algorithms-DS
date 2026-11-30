package leetcode

// LeetCode #731 - My Calendar II
//
// A new event is refused when it crosses an overlap that is already stored, since that would make three bookings.
type MyCalendarTwo struct {
	bookings [][2]int
	overlaps [][2]int
}

func NewMyCalendarTwo() *MyCalendarTwo {
	return &MyCalendarTwo{}
}

func (c *MyCalendarTwo) Book(start, end int) bool {
	for _, overlap := range c.overlaps {
		if start < overlap[1] && overlap[0] < end {
			return false
		}
	}
	for _, booking := range c.bookings {
		if start < booking[1] && booking[0] < end {
			c.overlaps = append(c.overlaps, [2]int{max(start, booking[0]), min(end, booking[1])})
		}
	}
	c.bookings = append(c.bookings, [2]int{start, end})
	return true
}
