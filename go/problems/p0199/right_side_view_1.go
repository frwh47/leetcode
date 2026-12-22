package p0199

type Solution1 struct{}

// 按层遍历树，记录每一层最右侧的节点
// 时间复杂度 O(N) 树的节点个数
// 空间复杂度 O(W) 节点最多的层的节点数
func (so *Solution1) rightSideView(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}
	answer := make([]int, 0, 16)
	queue := make([]*TreeNode, 0, 256)
	queue = append(queue, root)

	for len(queue) > 0 {
		qn := len(queue)
		// 每一层最后一个节点就是右视图看到的节点
		answer = append(answer, queue[qn-1].Val)

		for i := 0; i < qn; i++ {
			node := queue[0]
			queue = queue[1:]

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}
	return answer
}
