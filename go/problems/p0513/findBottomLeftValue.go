package p0513

import "leetcode/golang/problems/common"

type (
	TreeNode            = common.TreeNode
	findBottomLeftValue interface {
		findBottomLeftValue(root *TreeNode) int
	}
)
