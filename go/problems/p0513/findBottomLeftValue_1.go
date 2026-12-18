package p0513

import "leetcode/golang/problems/common"

type Solution1 struct {
}

func (s *Solution1) findBottomLeftValue(root *common.TreeNode) int {
	if root == nil {
		return 0
	}
	maxHeight := 0
	var leftMostNode *common.TreeNode = nil

	var dfs func(root *common.TreeNode, height int)
	dfs = func(root *common.TreeNode, height int) {
		if root == nil {
			return
		}
		dfs(root.Left, height+1)
		dfs(root.Right, height+1)
		if height > maxHeight {
			maxHeight = height
			leftMostNode = root
		}
	}

	dfs(root, 1)
	return leftMostNode.Val
}
