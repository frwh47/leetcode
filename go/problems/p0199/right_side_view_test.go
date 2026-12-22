package p0199

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func TestRightSideView_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []any{1, 2, 3, nil, 5, nil, 4}
		root := common.BuildTree(nums)
		expected := []int{1, 3, 4}
		actual := so.rightSideView(root)
		assert.EqualValues(t, expected, actual)

		nums = []any{1, 2, 3, 4, nil, nil, nil, nil, 5}
		root = common.BuildTree(nums)
		expected = []int{1, 3, 4, 5}
		actual = so.rightSideView(root)
		assert.EqualValues(t, expected, actual)
	}
}

func solutions() []rightSideView {
	return []rightSideView{
		&Solution1{}, &Solution2{}, &Solution2g{},
	}
}
