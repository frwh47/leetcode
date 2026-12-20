package p2130

import (
	"math"
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestPairSum_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []int{}
		head := common.BuildLinkedList(nums)
		assert.Equal(t, math.MinInt, so.pairSum(head))
		assert.EqualValues(t, nums, common.LinkedListToSlice(head))

		nums = []int{1, 2}
		head = common.BuildLinkedList(nums)
		assert.Equal(t, 3, so.pairSum(head))
		assert.EqualValues(t, nums, common.LinkedListToSlice(head))

		nums = []int{1, 3, 5, 7}
		head = common.BuildLinkedList(nums)
		assert.Equal(t, 8, so.pairSum(head))
		assert.EqualValues(t, nums, common.LinkedListToSlice(head))

		nums = []int{1, 3, 4, 5, 7, 9}
		head = common.BuildLinkedList(nums)
		assert.Equal(t, 10, so.pairSum(head))
		assert.EqualValues(t, nums, common.LinkedListToSlice(head))

		nums = []int{1, 3, 5, 7, 9, 10, 8, 6, 4, 2}
		head = common.BuildLinkedList(nums)
		assert.Equal(t, 19, so.pairSum(head))
		assert.EqualValues(t, nums, common.LinkedListToSlice(head))
	}
}

func solutions() []maximumTwinSum {
	return []maximumTwinSum{
		&Solution1{}, &Solution2{},
	}
}
