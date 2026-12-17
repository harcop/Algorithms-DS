package leetcode

import "sort"

// LeetCode #981 - Time Based Key-Value Store
//
// Values for a key are stored in time order, so the latest one at or before the asked time is a binary search away.
type timeValue struct {
	time  int
	value string
}

type TimeMap struct {
	values map[string][]timeValue
}

func NewTimeMap() TimeMap {
	return TimeMap{values: map[string][]timeValue{}}
}

func (store *TimeMap) Set(key string, value string, timestamp int) {
	store.values[key] = append(store.values[key], timeValue{time: timestamp, value: value})
}

func (store *TimeMap) Get(key string, timestamp int) string {
	entries := store.values[key]
	index := sort.Search(len(entries), func(i int) bool {
		return entries[i].time > timestamp
	}) - 1
	if index < 0 {
		return ""
	}
	return entries[index].value
}
