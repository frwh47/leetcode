package p0236

import "leetcode/golang/problems/common"

type (
	TreeNode       = common.TreeNode
	commonAncestor interface {
		lowestCommonAncestor(root, p, q *TreeNode) *TreeNode
	}
)
