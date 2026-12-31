package leetcode

import "testing"

type immutableNode struct {
	value int
	next  *immutableNode
	out   *[]int
}

func (n *immutableNode) GetNext() ImmutableListNode {
	if n.next == nil {
		return nil
	}
	return n.next
}

func (n *immutableNode) PrintValue() {
	*n.out = append(*n.out, n.value)
}

func makeImmutableList(values []int, out *[]int) ImmutableListNode {
	var head *immutableNode
	for i := len(values) - 1; i >= 0; i-- {
		head = &immutableNode{value: values[i], next: head, out: out}
	}
	return head
}

func TestPrintLinkedListInReverseExamples(t *testing.T) {
	cases := [][]int{{1, 2, 3, 4}, {0, -4, -1, 3, -5}, {-2, 0, 6, 4, 4, -6}}
	for _, values := range cases {
		got := []int{}
		printLinkedListInReverse(makeImmutableList(values, &got))
		want := append([]int(nil), values...)
		for i, j := 0, len(want)-1; i < j; i, j = i+1, j-1 {
			want[i], want[j] = want[j], want[i]
		}
		if !sameInts(got, want) {
			t.Fatalf("printLinkedListInReverse(%v) = %v, want %v", values, got, want)
		}
	}
}
