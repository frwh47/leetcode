package p2095

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDeleteMiddle_1(t *testing.T) {
	for _, s := range solutions() {
		head := buildLinkedList([]int{1, 2, 3, 4, 5})
		expected := buildLinkedList([]int{1, 2, 4, 5})
		actual := s.deleteMiddle(head)
		assert.EqualValues(t, toSlice(expected), toSlice(actual))

		head = buildLinkedList([]int{1, 2, 3, 4})
		expected = buildLinkedList([]int{1, 2, 4})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, toSlice(expected), toSlice(actual))

		head = buildLinkedList([]int{1, 2})
		expected = buildLinkedList([]int{1})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, toSlice(expected), toSlice(actual))

		head = buildLinkedList([]int{1})
		expected = buildLinkedList([]int{})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, toSlice(expected), toSlice(actual))

		head = buildLinkedList([]int{})
		expected = buildLinkedList([]int{})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, toSlice(expected), toSlice(actual))
	}
}

func toSlice(head *ListNode) []int {
	values := make([]int, 0, 10)
	for p := head; p != nil; p = p.Next {
		values = append(values, p.Val)
	}
	return values
}

func buildLinkedList(nums []int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for _, n := range nums {
		node := &ListNode{Val: n}
		tail.Next = node
		tail = node
	}
	return dummy.Next
}

func solutions() []deleteMiddleNode {
	return []deleteMiddleNode{
		&Solution1{}, &Solution2{},
	}
}
