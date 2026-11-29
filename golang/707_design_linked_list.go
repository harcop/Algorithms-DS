package leetcode

// LeetCode #707 - Design Linked List
//
// A dummy head keeps insertion and deletion at the front the same as every other index.
type linkedNode struct {
	val  int
	next *linkedNode
}

type MyLinkedList struct {
	head *linkedNode
	size int
}

func NewMyLinkedList() *MyLinkedList {
	return &MyLinkedList{head: &linkedNode{}}
}

func (l *MyLinkedList) Get(index int) int {
	node := l.nodeAt(index)
	if node == nil {
		return -1
	}
	return node.val
}

func (l *MyLinkedList) AddAtHead(val int) { l.AddAtIndex(0, val) }

func (l *MyLinkedList) AddAtTail(val int) { l.AddAtIndex(l.size, val) }

func (l *MyLinkedList) AddAtIndex(index, val int) {
	if index < 0 || index > l.size {
		return
	}
	prev := l.head
	for index > 0 {
		prev = prev.next
		index--
	}
	prev.next = &linkedNode{val: val, next: prev.next}
	l.size++
}

func (l *MyLinkedList) DeleteAtIndex(index int) {
	if index < 0 || index >= l.size {
		return
	}
	prev := l.head
	for index > 0 {
		prev = prev.next
		index--
	}
	prev.next = prev.next.next
	l.size--
}

func (l *MyLinkedList) nodeAt(index int) *linkedNode {
	if index < 0 || index >= l.size {
		return nil
	}
	node := l.head.next
	for index > 0 {
		node = node.next
		index--
	}
	return node
}
