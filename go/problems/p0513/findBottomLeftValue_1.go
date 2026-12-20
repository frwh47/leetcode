package p0513

type Solution1 struct{}

func (s *Solution1) findBottomLeftValue(root *TreeNode) int {
	if root == nil {
		return 0
	}
	maxHeight := 0
	var leftMostNode *TreeNode = nil

	var dfs func(root *TreeNode, height int)
	dfs = func(root *TreeNode, height int) {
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
