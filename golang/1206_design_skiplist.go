package leetcode

import "math/rand"

// LeetCode #1206 - Design Skiplist
//
// Each node gets a random height, and every level is a sorted list whose links skip ahead to the target.
const skiplistMaxLevel = 16

type skiplistNode struct {
	value int
	next  []*skiplistNode
}

type Skiplist struct {
	head *skiplistNode
}

func NewSkiplist() *Skiplist {
	return &Skiplist{head: &skiplistNode{next: make([]*skiplistNode, skiplistMaxLevel)}}
}

func (s *Skiplist) predecessors(target int) []*skiplistNode {
	before := make([]*skiplistNode, skiplistMaxLevel)
	node := s.head
	for level := skiplistMaxLevel - 1; level >= 0; level-- {
		for node.next[level] != nil && node.next[level].value < target {
			node = node.next[level]
		}
		before[level] = node
	}
	return before
}

func (s *Skiplist) Search(target int) bool {
	next := s.predecessors(target)[0].next[0]
	return next != nil && next.value == target
}

func (s *Skiplist) Add(num int) {
	before := s.predecessors(num)
	level := 1
	for level < skiplistMaxLevel && rand.Intn(2) == 0 {
		level++
	}
	node := &skiplistNode{value: num, next: make([]*skiplistNode, level)}
	for i := 0; i < level; i++ {
		node.next[i] = before[i].next[i]
		before[i].next[i] = node
	}
}

func (s *Skiplist) Erase(num int) bool {
	before := s.predecessors(num)
	target := before[0].next[0]
	if target == nil || target.value != num {
		return false
	}
	for level := 0; level < len(target.next); level++ {
		before[level].next[level] = target.next[level]
	}
	return true
}
