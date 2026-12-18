package p0098

import (
	"math"

	"leetcode/golang/problems/common"
)

type Solution1 struct{}

func (s *Solution1) isValidBST(root *common.TreeNode) bool {
	return helper(root, math.MinInt, math.MaxInt)
}

func helper(root *common.TreeNode, min, max int) bool {
	if root == nil {
		return true
	}
	if !(min < root.Val && root.Val < max) {
		return false
	}
	return helper(root.Left, min, root.Val) && helper(root.Right, root.Val, max)
}
