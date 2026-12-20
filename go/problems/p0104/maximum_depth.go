package p0104

import "leetcode/golang/problems/common"

type (
	TreeNode     = common.TreeNode
	maximumDepth interface {
		maxDepth(root *TreeNode) int
	}
)
