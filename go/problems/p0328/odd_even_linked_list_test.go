package p0328

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func Test_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []int{1, 2, 3, 4, 5}
		expected := []int{1, 3, 5, 2, 4}
		head := common.BuildLinkedList(nums)
		actual := so.oddEvenList(head)
		assert.EqualValues(t, expected, common.LinkedListToSlice(actual))

		nums = []int{1, 2, 3, 4, 5, 6}
		expected = []int{1, 3, 5, 2, 4, 6}
		head = common.BuildLinkedList(nums)
		actual = so.oddEvenList(head)
		assert.EqualValues(t, expected, common.LinkedListToSlice(actual))

		nums = []int{}
		expected = []int{}
		head = common.BuildLinkedList(nums)
		actual = so.oddEvenList(head)
		assert.EqualValues(t, expected, common.LinkedListToSlice(actual))

		nums = []int{1}
		expected = []int{1}
		head = common.BuildLinkedList(nums)
		actual = so.oddEvenList(head)
		assert.EqualValues(t, expected, common.LinkedListToSlice(actual))

		nums = []int{1, 2}
		expected = []int{1, 2}
		head = common.BuildLinkedList(nums)
		actual = so.oddEvenList(head)
		assert.EqualValues(t, expected, common.LinkedListToSlice(actual))

		nums = []int{1, 2, 3}
		expected = []int{1, 3, 2}
		head = common.BuildLinkedList(nums)
		actual = so.oddEvenList(head)
		assert.EqualValues(t, expected, common.LinkedListToSlice(actual))
	}
}

func solutions() []oddEvenList {
	return []oddEvenList{
		&Solution1{}, &Solution2{},
	}
}
