package p1448

import "math"

type Solution1 struct{}

// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(h) 树的高度
func (so *Solution1) goodNodes(root *TreeNode) int {
	return dfs1(root, math.MinInt)
}

func dfs1(root *TreeNode, currentMax int) int {
	if root == nil {
		return 0
	}
	count := 0
	if root.Val >= currentMax {
		count++
	}
	newMax := max(currentMax, root.Val)
	count += dfs1(root.Left, newMax)
	count += dfs1(root.Right, newMax)
	return count
}
