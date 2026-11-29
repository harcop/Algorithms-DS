package leetcode

// LeetCode #705 - Design HashSet
//
// Keys land in a short list of buckets, and a bucket is scanned before a key is added or removed.
type MyHashSet struct {
	buckets [][]int
}

func NewMyHashSet() *MyHashSet {
	return &MyHashSet{buckets: make([][]int, 1000)}
}

func (s *MyHashSet) Add(key int) {
	bucket := &s.buckets[key%len(s.buckets)]
	for _, value := range *bucket {
		if value == key {
			return
		}
	}
	*bucket = append(*bucket, key)
}

func (s *MyHashSet) Remove(key int) {
	bucket := &s.buckets[key%len(s.buckets)]
	for i, value := range *bucket {
		if value != key {
			continue
		}
		*bucket = append((*bucket)[:i], (*bucket)[i+1:]...)
		return
	}
}

func (s *MyHashSet) Contains(key int) bool {
	for _, value := range s.buckets[key%len(s.buckets)] {
		if value == key {
			return true
		}
	}
	return false
}
