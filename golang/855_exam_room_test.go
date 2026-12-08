package leetcode

import "testing"

func TestExamRoomExample(t *testing.T) {
	room := NewExamRoom(10)
	got := []int{room.Seat(), room.Seat(), room.Seat(), room.Seat()}
	room.Leave(4)
	got = append(got, room.Seat())
	want := []int{0, 9, 4, 2, 5}
	if !sameInts(got, want) {
		t.Fatalf("ExamRoom seats = %v, want %v", got, want)
	}
}
