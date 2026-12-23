package p0700

import "leetcode/golang/problems/common"

type TreeNode = common.TreeNode
type searchBST interface {
	searchBST(root *TreeNode, val int) *TreeNode
}
