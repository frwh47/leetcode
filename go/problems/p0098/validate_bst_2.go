package p0098

import "leetcode/golang/problems/common"

type Solution2 struct{}

func (s *Solution2) isValidBST(root *common.TreeNode) bool {
	var pre *common.TreeNode = nil
	var visitInOrder func(root *common.TreeNode) bool
	visitInOrder = func(root *common.TreeNode) bool {
		if root == nil {
			return true
		}

		valid := visitInOrder(root.Left)

		if pre != nil {
			valid = valid && pre.Val < root.Val
		}
		pre = root

		valid = valid && visitInOrder(root.Right)
		return valid
	}

	return visitInOrder(root)
}
