package leetcode

// LeetCode #1146 - Snapshot Array
//
// Each index keeps the values written at each snapshot id, and a get walks back to the latest write at or before that snapshot.
type SnapshotArray struct {
	history [][][2]int
	snapID  int
}

func NewSnapshotArray(length int) *SnapshotArray {
	return &SnapshotArray{history: make([][][2]int, length)}
}

func (s *SnapshotArray) Set(index int, val int) {
	records := s.history[index]
	if len(records) > 0 && records[len(records)-1][0] == s.snapID {
		s.history[index][len(records)-1][1] = val
		return
	}
	s.history[index] = append(records, [2]int{s.snapID, val})
}

func (s *SnapshotArray) Snap() int {
	id := s.snapID
	s.snapID++
	return id
}

func (s *SnapshotArray) Get(index int, snapID int) int {
	records := s.history[index]
	low, high := 0, len(records)
	for low < high {
		mid := (low + high) / 2
		if records[mid][0] > snapID {
			high = mid
			continue
		}
		low = mid + 1
	}
	if low == 0 {
		return 0
	}
	return records[low-1][1]
}
