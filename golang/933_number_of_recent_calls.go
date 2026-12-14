package leetcode

// LeetCode #933 - Number of Recent Calls
//
// Pings older than 3000 seconds fall off the front of the queue.
type RecentCounter struct {
	times []int
}

func NewRecentCounter() RecentCounter {
	return RecentCounter{}
}

func (counter *RecentCounter) Ping(t int) int {
	counter.times = append(counter.times, t)
	for counter.times[0] < t-3000 {
		counter.times = counter.times[1:]
	}
	return len(counter.times)
}
