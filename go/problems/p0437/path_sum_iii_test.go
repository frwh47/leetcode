package p0437

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func Test_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []int{10, 5, -3, 3, 2, 0, 11, 3, -2, 0, 1}
		root := common.BuildTree(nums)
		assert.Equal(t, 3, so.pathSum(root, 8))

		nums = []int{5, 4, 8, 11, 0, 13, 4, 7, 2, 0, 0, 5, 1}
		root = common.BuildTree(nums)
		assert.Equal(t, 3, so.pathSum(root, 22))
	}
}

func solutions() []pathSum {
	return []pathSum{
		&Solution1{}, &Solution2{}, &Solution3{},
	}
}
