package p0104

type Solution3 struct{}

// BFS, Slice 2，遍历一层后试图释放元素
// 时间复杂度 O(N)
// 空间复杂度 O(N)  树的最大宽度w = 节点最多一层的节点数。
// 最坏情况，满二叉树w=N/2；最佳情况，退化成链表w=1
// 切片底层是数组，append会自动伸缩，通常不能准确的分配 w 空间，还是 O(N)
func (so *Solution3) maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	queue := make([]*TreeNode, 0, 100)
	queue = append(queue, root)

	depth := 0
	for len(queue) > 0 {
		qn := len(queue)
		for i := 0; i < qn; i++ {
			node := queue[0]
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		queue = queue[qn:]
		depth++
	}
	return depth
}
