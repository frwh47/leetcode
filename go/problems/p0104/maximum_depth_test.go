package p0104

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestMaxDepth_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []any{}
		root := common.BuildTree(nums)
		assert.Equal(t, 0, so.maxDepth(root))

		nums = []any{1}
		root = common.BuildTree(nums)
		assert.Equal(t, 1, so.maxDepth(root))

		nums = []any{1, 2}
		root = common.BuildTree(nums)
		assert.Equal(t, 2, so.maxDepth(root))

		nums = []any{1, 2, 3}
		root = common.BuildTree(nums)
		assert.Equal(t, 2, so.maxDepth(root))

		nums = []any{1, 2, 3, 4}
		root = common.BuildTree(nums)
		assert.Equal(t, 3, so.maxDepth(root))

		nums = []any{1, 2, 3, 4, 5, 6, 7}
		root = common.BuildTree(nums)
		assert.Equal(t, 3, so.maxDepth(root))

		nums = []any{1, 2, 3, 4, 5, 6, 7, 8}
		root = common.BuildTree(nums)
		assert.Equal(t, 4, so.maxDepth(root))
	}
}

func solutions() []maximumDepth {
	return []maximumDepth{
		&Solution1{}, &Solution2{}, &Solution3{}, &Solution4{},
	}
}
