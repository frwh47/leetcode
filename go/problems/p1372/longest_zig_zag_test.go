package p1372

import (
	"leetcode/golang/problems/common"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLongestZigZag(t *testing.T) {
	for _, so := range solutions() {
		nums := []any{1, 2, 3, 4, 5, 6}
		root := common.BuildTree(nums)
		assert.Equal(t, 2, so.longestZigZag(root))

		nums = []any{1, 2, 3, 4, 5, 6}
		root = common.BuildTree(nums)
		common.PrintTree(root)
		assert.Equal(t, 2, so.longestZigZag(root))
	}
}

func solutions() []longestZigZag {
	return []longestZigZag{
		&Solution1{}, &Solution1g{}, &Solution2{}, &Solution2g{},
	}
}
