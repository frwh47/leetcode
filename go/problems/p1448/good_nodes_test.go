package p1448

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func Test_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []int{3, 1, 4, 3, -1, 1, 5}
		root := common.BuildTree(nums)
		assert.Equal(t, 4, so.goodNodes(root))

		nums = []int{3, 3, -1, 4, 2}
		root = common.BuildTree(nums)
		assert.Equal(t, 3, so.goodNodes(root))

		nums = []int{1}
		root = common.BuildTree(nums)
		assert.Equal(t, 1, so.goodNodes(root))

		nums = []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
		root = common.BuildTree(nums)
		assert.Equal(t, 9, so.goodNodes(root))

		nums = []int{6, 5, 4, 3, 2, 1}
		root = common.BuildTree(nums)
		assert.Equal(t, 1, so.goodNodes(root))
	}
}

func solutions() []goodNodes {
	return []goodNodes{
		&Solution1g{}, &Solution1{}, &Solution2{},
	}
}
