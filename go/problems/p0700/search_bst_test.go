package p0700

import (
	"leetcode/golang/problems/common"
	"testing"

	"github.com/stretchr/testify/assert"
)

func solutions() []searchBST {
	return []searchBST{
		&Solution1{}, &Solution2{},
	}
}

func TestSearchBST(t *testing.T) {
	for _, s := range solutions() {
		data := []any{}
		root := common.BuildTree(data)
		assert.Nil(t, s.searchBST(root, 0))

		data = []any{4, 2, 7, 1, 3}
		root = common.BuildTree(data)
		assert.Nil(t, s.searchBST(root, 0))

		assert.Equal(t, root, s.searchBST(root, 4))
		assert.Equal(t, root.Left, s.searchBST(root, 2))
		assert.Equal(t, root.Left.Right, s.searchBST(root, 3))
		assert.Equal(t, root.Right, s.searchBST(root, 7))
	}
}
