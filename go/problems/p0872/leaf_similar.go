package p0872

import "leetcode/golang/problems/common"

type TreeNode = common.TreeNode

type leafSimilar interface {
	leafSimilar(root1, root2 *TreeNode) bool
}
