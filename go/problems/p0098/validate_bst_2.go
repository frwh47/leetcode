package p0098

type Solution2 struct{}

func (s *Solution2) isValidBST(root *TreeNode) bool {
	var pre *TreeNode = nil
	var visitInOrder func(root *TreeNode) bool
	visitInOrder = func(root *TreeNode) bool {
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
