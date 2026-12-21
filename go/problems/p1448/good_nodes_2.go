package p1448

import "math"

type Solution2 struct{}

type frame struct {
	node       *TreeNode
	currentMax int
}

// 迭代DFS，显示栈防止栈太深溢出，递归栈太深时用显示栈性能更好
// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(h) 树的高度
func (so *Solution2) goodNodes(root *TreeNode) int {
	if root == nil {
		return 0
	}
	stack := make([]frame, 0, 16)
	stack = append(stack, frame{node: root, currentMax: math.MinInt})
	count := 0
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if f.node.Val >= f.currentMax {
			count++
		}
		newMax := max(f.currentMax, f.node.Val)
		if f.node.Left != nil {
			stack = append(stack, frame{node: f.node.Left, currentMax: newMax})
		}
		if f.node.Right != nil {
			stack = append(stack, frame{node: f.node.Right, currentMax: newMax})
		}
	}
	return count
}
