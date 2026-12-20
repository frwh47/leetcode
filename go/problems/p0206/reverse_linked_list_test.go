package p0206

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestReverseList_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []int{}
		head := common.BuildLinkedList(nums)
		actual := so.reverseList(head)
		assert.EqualValues(t, []int{}, common.LinkedListToSlice(actual))

		nums = []int{1}
		head = common.BuildLinkedList(nums)
		actual = so.reverseList(head)
		assert.EqualValues(t, []int{1}, common.LinkedListToSlice(actual))

		nums = []int{1, 2}
		head = common.BuildLinkedList(nums)
		actual = so.reverseList(head)
		assert.EqualValues(t, []int{2, 1}, common.LinkedListToSlice(actual))

		nums = []int{1, 2, 3}
		head = common.BuildLinkedList(nums)
		actual = so.reverseList(head)
		assert.EqualValues(t, []int{3, 2, 1}, common.LinkedListToSlice(actual))

		nums = []int{1, 3, 5, 7, 9}
		head = common.BuildLinkedList(nums)
		actual = so.reverseList(head)
		assert.EqualValues(t, []int{9, 7, 5, 3, 1}, common.LinkedListToSlice(actual))
	}
}

func solutions() []reverseList {
	return []reverseList{
		&Solution0{}, &Solution1{}, &Solution2{},
	}
}
