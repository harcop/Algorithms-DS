package leetcode

import "sort"

// LeetCode #715 - Range Module
//
// Tracked spans stay sorted and disjoint, so an add merges into them and a removal splits them.
type RangeModule struct {
	spans [][2]int
}

func NewRangeModule() *RangeModule {
	return &RangeModule{}
}

func (rm *RangeModule) AddRange(left, right int) {
	merged := make([][2]int, 0, len(rm.spans)+1)
	i := 0
	for i < len(rm.spans) && rm.spans[i][1] < left {
		merged = append(merged, rm.spans[i])
		i++
	}
	for i < len(rm.spans) && rm.spans[i][0] <= right {
		left = min(left, rm.spans[i][0])
		right = max(right, rm.spans[i][1])
		i++
	}
	merged = append(merged, [2]int{left, right})
	merged = append(merged, rm.spans[i:]...)
	rm.spans = merged
}

func (rm *RangeModule) QueryRange(left, right int) bool {
	i := sort.Search(len(rm.spans), func(i int) bool {
		return rm.spans[i][1] > left
	})
	return i < len(rm.spans) && rm.spans[i][0] <= left && rm.spans[i][1] >= right
}

func (rm *RangeModule) RemoveRange(left, right int) {
	updated := make([][2]int, 0, len(rm.spans)+1)
	for _, span := range rm.spans {
		if span[1] <= left || span[0] >= right {
			updated = append(updated, span)
			continue
		}
		if span[0] < left {
			updated = append(updated, [2]int{span[0], left})
		}
		if span[1] > right {
			updated = append(updated, [2]int{right, span[1]})
		}
	}
	rm.spans = updated
}
