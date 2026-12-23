package p0450

type Solution3 struct{}

// 递归 + 节点替换 ，递归最优方案
// 时间复杂度 O(H)
// 空间复杂度 O(H)
func (s *Solution3) deleteNode(root *TreeNode, key int) *TreeNode {
	if root == nil {
		return nil
	}
	if key < root.Val {
		root.Left = s.deleteNode(root.Left, key)
	} else if key > root.Val {
		root.Right = s.deleteNode(root.Right, key)
	} else {
		if root.Left == nil {
			// 左子树为空，用右孩子节点接任
			// 这个分支可以没有，各个版本需要保持一致，不然接任者不一样，删除后的结果不一致
			return root.Right
		}
		if root.Right == nil {
			// 右子树为空，用左孩子节点接任
			return root.Left
		}

		// 找中序后继节点接任
		successor, successorParent := root.Right, root
		for successor.Left != nil {
			successorParent = successor
			successor = successor.Left
		}

		successor.Left = root.Left
		if successorParent != root {
			successorParent.Left = successor.Right
			successor.Right = root.Right
		}
		return successor
	}
	return root
}
