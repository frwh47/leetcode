package p1372

type Solution2 struct{}

// 时间复杂度 O(N) N 为节点数量
// 空间复杂度 O(H) H 为树的高度
func (so *Solution2) longestZigZag(root *TreeNode) int {
	if root == nil {
		return 0
	}
	_, _, longest := preOrder4(root)
	return longest
}

func preOrder4(node *TreeNode) (left, right, longest int) {
	if node == nil {
		return
	}
	if node.Left != nil {
		_, right1, longest1 := preOrder4(node.Left)
		left = right1 + 1
		longest = max(longest, longest1)
	}
	if node.Right != nil {
		left2, _, longest2 := preOrder4(node.Right)
		right = left2 + 1
		longest = max(longest, longest2)
	}
	longest = max(longest, left, right)
	return
}
