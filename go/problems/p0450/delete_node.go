package p0450

import "leetcode/golang/problems/common"

type (
	TreeNode        = common.TreeNode
	deleteNodeInBST interface {
		deleteNode(root *TreeNode, key int) *TreeNode
	}
)
