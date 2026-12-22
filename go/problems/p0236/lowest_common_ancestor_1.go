package p0236

type Solution1 struct{}

// 时间复杂度 O(N) N树的节点个数
// 空间复杂度 O(H) H树的高度，当退化成链表时是最坏情况O(N)
func (so *Solution1) lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil || p == nil || q == nil {
		return nil
	}
	if root == p || root == q {
		return root
	}
	left := so.lowestCommonAncestor(root.Left, p, q)
	right := so.lowestCommonAncestor(root.Right, p, q)

	if left != nil && right != nil {
		return root
	}
	if left != nil {
		return left
	}
	if right != nil {
		return right
	}
	return nil
}
