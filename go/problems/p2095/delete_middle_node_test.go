package p2095

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestDeleteMiddle_1(t *testing.T) {
	for _, s := range solutions() {
		head := common.BuildLinkedList([]int{1, 2, 3, 4, 5})
		expected := common.BuildLinkedList([]int{1, 2, 4, 5})
		actual := s.deleteMiddle(head)
		assert.EqualValues(t, common.LinkedListToSlice(expected), common.LinkedListToSlice(actual))

		head = common.BuildLinkedList([]int{1, 2, 3, 4})
		expected = common.BuildLinkedList([]int{1, 2, 4})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, common.LinkedListToSlice(expected), common.LinkedListToSlice(actual))

		head = common.BuildLinkedList([]int{1, 2})
		expected = common.BuildLinkedList([]int{1})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, common.LinkedListToSlice(expected), common.LinkedListToSlice(actual))

		head = common.BuildLinkedList([]int{1})
		expected = common.BuildLinkedList([]int{})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, common.LinkedListToSlice(expected), common.LinkedListToSlice(actual))

		head = common.BuildLinkedList([]int{})
		expected = common.BuildLinkedList([]int{})
		actual = s.deleteMiddle(head)
		assert.EqualValues(t, common.LinkedListToSlice(expected), common.LinkedListToSlice(actual))
	}
}

func solutions() []deleteMiddleNode {
	return []deleteMiddleNode{
		&Solution1{}, &Solution2{},
	}
}
