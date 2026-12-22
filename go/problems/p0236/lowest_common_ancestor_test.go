package p0236

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func Test_1(t *testing.T) {
	for _, so := range solutions() {
		nums := []any{3, 5, 1, 6, 2, 0, 8, nil, nil, 7, 4}
		root := common.BuildTree(nums)
		p := root.Left
		q := root.Right
		expected := root
		actual := so.lowestCommonAncestor(root, p, q)
		assert.Equal(t, expected, actual)

		p = root.Left.Left
		q = root.Right.Right
		expected = root
		actual = so.lowestCommonAncestor(root, p, q)
		assert.Equal(t, expected, actual)

		p = root.Left.Right.Left
		q = root.Right.Left
		expected = root
		actual = so.lowestCommonAncestor(root, p, q)
		assert.Equal(t, expected, actual)

		p = root.Left.Left
		q = root.Left
		expected = root.Left
		actual = so.lowestCommonAncestor(root, p, q)
		assert.Equal(t, expected, actual)

		p = root.Left.Left
		q = root.Left.Right.Right
		expected = root.Left
		actual = so.lowestCommonAncestor(root, p, q)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []commonAncestor {
	return []commonAncestor{
		&Solution1{}, &Solution2{},
	}
}
