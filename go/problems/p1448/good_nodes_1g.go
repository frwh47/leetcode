package p1448

import "math"

type Solution1g struct{}

// Solution1更好
// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(h) 树的高度
func (so *Solution1g) goodNodes(root *TreeNode) int {
	count := 0
	dfs1g(root, math.MinInt, &count)
	return count
}

func dfs1g(root *TreeNode, currentMax int, count *int) {
	if root == nil {
		return
	}
	if root.Val >= currentMax {
		*count++
	}
	currentMax = max(currentMax, root.Val)
	dfs1g(root.Left, currentMax, count)
	dfs1g(root.Right, currentMax, count)
}
