package p0437

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func Test_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []any{10, 5, -3, 3, 2, nil, 11, 3, -2, nil, 1}
		root := common.BuildTree(nums)
		assert.Equal(t, 3, so.pathSum(root, 8))

		nums = []any{5, 4, 8, 11, nil, 13, 4, 7, 2, nil, nil, 5, 1}
		root = common.BuildTree(nums)
		assert.Equal(t, 3, so.pathSum(root, 22))
	}
}

func solutions() []pathSum {
	return []pathSum{
		&Solution1{}, &Solution2{}, &Solution3{}, &Solution4{},
	}
}
