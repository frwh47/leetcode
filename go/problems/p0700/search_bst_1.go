package p0700

type Solution1 struct{}

// 时间复杂度 O(H)  H为树的高度
// 空间复杂度 O(H)
func (s *Solution1) searchBST(root *TreeNode, val int) *TreeNode {
	if root == nil || root.Val == val {
		return root
	}
	if val < root.Val {
		return s.searchBST(root.Left, val)
	}
	return s.searchBST(root.Right, val)
}
