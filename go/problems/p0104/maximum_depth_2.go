package p0104

type Solution2 struct{}

// BFS, Slice 1 
// 时间复杂度 O(N)
// 空间复杂度 O(N) queue里存了所有节点
func (so *Solution2) maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	queue := make([]*TreeNode, 0, 100)
	queue = append(queue, root)

	depth, head := 0, 0
	for len(queue) > head {
		qn := len(queue)
		for i := head; i < qn; i++ {
			node := queue[i]
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		depth++
		head = qn
	}
	return depth
}
