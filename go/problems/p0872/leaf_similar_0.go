package p0872

type Solution0 struct{}

// 时间复杂度 O(N1+N2) 节点数
// 空间复杂度 O(H1+H2) 树的高度 最坏情况 O(N1+N2)
func (so *Solution0) leafSimilar(root1, root2 *TreeNode) bool {
	stack1 := make([]*TreeNode, 0, 16)
	stack2 := make([]*TreeNode, 0, 16)
	if root1 != nil {
		stack1 = append(stack1, root1)
	}
	if root2 != nil {
		stack2 = append(stack2, root2)
	}

	for len(stack1) > 0 && len(stack2) > 0 {
		if nextLeaf(&stack1) != nextLeaf(&stack2) {
			return false
		}
	}
	return len(stack1) == 0 && len(stack2) == 0
}

func nextLeaf(stack *[]*TreeNode) int {
	for len(*stack) > 0 {
		// 出栈
		node := (*stack)[len(*stack)-1]
		*stack = (*stack)[:len(*stack)-1]

		if node.Left == nil && node.Right == nil {
			// 找到叶子节点
			return node.Val
		}

		// 先序遍历，parent->left->right，入栈时先右后左，出栈才是先左后右
		if node.Right != nil {
			*stack = append(*stack, node.Right)
		}
		if node.Left != nil {
			*stack = append(*stack, node.Left)
		}
	}
	return -1
}
