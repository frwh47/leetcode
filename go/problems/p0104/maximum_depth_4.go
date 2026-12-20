package p0104

import "container/list"

type Solution4 struct{}

// BFS，list 出队时释放元素
// 时间复杂度 O(N)
// 空间复杂度 O(w)  树的最大宽度w = 节点最多一层的节点数。
// 最坏情况，满二叉树w=N/2；最佳情况，退化成链表w=1
// 用list做queue，出队时删除元素，精确地分配O(w)空间
func (so *Solution4) maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}

	queue := list.New()
	queue.PushBack(root)

	depth := 0
	for queue.Len() > 0 {
		qn := queue.Len()
		for i := 0; i < qn; i++ {
			elem := queue.Front()
			node := elem.Value.(*TreeNode)
			queue.Remove(elem)

			if node.Left != nil {
				queue.PushBack(node.Left)
			}
			if node.Right != nil {
				queue.PushBack(node.Right)
			}
		}
		depth++
	}
	return depth
}
