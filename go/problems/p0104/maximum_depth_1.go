package p0104

type Solution1 struct{}

// 递归，DFS
// 时间复杂度 O(N)
// 空间复杂度 O(h)  递归栈深度 h = 树的高度。
// 最坏 O(N) 退化成链表， 平均 O(logN) 平衡树
func (so *Solution1) maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	return max(so.maxDepth(root.Left), so.maxDepth(root.Right)) + 1
}
