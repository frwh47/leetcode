package p1448

import "math"

type Solution1 struct{}

// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(h) 树的高度
func (so *Solution1) goodNodes(root *TreeNode) int {
	var dfs func(root *TreeNode, currentMax int) int
	dfs = func(root *TreeNode, currentMax int) int {
		if root == nil {
			return 0
		}
		count := 0
		if root.Val >= currentMax {
			count++
		}
		newMax := max(currentMax, root.Val)
		count += dfs(root.Left, newMax)
		count += dfs(root.Right, newMax)
		return count
	}
	return dfs(root, math.MinInt)
}
