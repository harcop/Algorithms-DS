package leetcode

import "sort"

// LeetCode #855 - Exam Room
//
// Occupied seats stay sorted, and the next student sits in the widest gap, preferring the lower index.
type ExamRoom struct {
	n     int
	seats []int
}

func NewExamRoom(n int) ExamRoom {
	return ExamRoom{n: n}
}

func (room *ExamRoom) Seat() int {
	if len(room.seats) == 0 {
		room.seats = []int{0}
		return 0
	}
	best, dist := 0, room.seats[0]
	for i := 1; i < len(room.seats); i++ {
		gap := (room.seats[i] - room.seats[i-1]) / 2
		if gap > dist {
			dist = gap
			best = room.seats[i-1] + gap
		}
	}
	if tail := room.n - 1 - room.seats[len(room.seats)-1]; tail > dist {
		best = room.n - 1
	}
	at := sort.SearchInts(room.seats, best)
	room.seats = append(room.seats, 0)
	copy(room.seats[at+1:], room.seats[at:])
	room.seats[at] = best
	return best
}

func (room *ExamRoom) Leave(p int) {
	at := sort.SearchInts(room.seats, p)
	room.seats = append(room.seats[:at], room.seats[at+1:]...)
}
