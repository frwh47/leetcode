package p0700

type Solution2 struct{}

// 时间复杂度 O(H) H为树的高度
// 空间复杂度 O(1)
func (s *Solution2) searchBST(root *TreeNode, val int) *TreeNode {
	for root != nil {
		if root.Val == val {
			return root
		}
		if val < root.Val {
			root = root.Left
		} else {
			root = root.Right
		}
	}

	return nil
}
