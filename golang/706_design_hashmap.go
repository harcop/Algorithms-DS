package leetcode

// LeetCode #706 - Design HashMap
//
// Each bucket stores key-value pairs, and a repeated key replaces the value already stored there.
type hashPair struct {
	key int
	val int
}

type MyHashMap struct {
	buckets [][]hashPair
}

func NewMyHashMap() *MyHashMap {
	return &MyHashMap{buckets: make([][]hashPair, 1000)}
}

func (m *MyHashMap) Put(key, val int) {
	bucket := &m.buckets[key%len(m.buckets)]
	for i, pair := range *bucket {
		if pair.key == key {
			(*bucket)[i].val = val
			return
		}
	}
	*bucket = append(*bucket, hashPair{key: key, val: val})
}

func (m *MyHashMap) Get(key int) int {
	for _, pair := range m.buckets[key%len(m.buckets)] {
		if pair.key == key {
			return pair.val
		}
	}
	return -1
}

func (m *MyHashMap) Remove(key int) {
	bucket := &m.buckets[key%len(m.buckets)]
	for i, pair := range *bucket {
		if pair.key != key {
			continue
		}
		*bucket = append((*bucket)[:i], (*bucket)[i+1:]...)
		return
	}
}
