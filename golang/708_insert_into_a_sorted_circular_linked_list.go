package leetcode

// LeetCode #708 - Insert into a Sorted Circular Linked List
//
// The new value sits between the two neighbors that already bracket it, or at the drop from the largest back to the smallest.
type circularNode struct {
	Val  int
	Next *circularNode
}

func insertCircular(head *circularNode, insertVal int) *circularNode {
	node := &circularNode{Val: insertVal}
	if head == nil {
		node.Next = node
		return node
	}
	cur := head
	for {
		next := cur.Next
		if cur.Val <= insertVal && insertVal <= next.Val {
			break
		}
		if cur.Val > next.Val && (insertVal >= cur.Val || insertVal <= next.Val) {
			break
		}
		cur = next
		if cur == head {
			break
		}
	}
	node.Next = cur.Next
	cur.Next = node
	return head
}
