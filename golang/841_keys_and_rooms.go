package leetcode

// LeetCode #841 - Keys and Rooms
//
// Each room's keys open more rooms, and the search starts from room zero.
func canVisitAllRooms(rooms [][]int) bool {
	seen := make([]bool, len(rooms))
	var visit func(int)
	visit = func(room int) {
		if seen[room] {
			return
		}
		seen[room] = true
		for _, key := range rooms[room] {
			visit(key)
		}
	}
	visit(0)
	for _, open := range seen {
		if !open {
			return false
		}
	}
	return true
}
