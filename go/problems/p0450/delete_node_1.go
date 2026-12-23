package p0450

type Solution1 struct{}

// 迭代 + 节点值替换
// 找到val=key的target节点，找target的后继，即target的右子树中找最左节点作为接任者
// 用接任者val替换target的val，接任者的右子树接到接任者父节点的左边
//
// 时间复杂度 O(H)
// 空间复杂度 O(1)
func (s *Solution1) deleteNode(root *TreeNode, key int) *TreeNode {
	dummy := &TreeNode{}
	dummy.Left = root
	// 先找到需要删除的节点，用dummy作为root的父节点，可以简化删除逻辑，不用单独处理删除root的情况
	target, targetParent := root, dummy
	for target != nil {
		if target.Val == key {
			break
		}
		targetParent = target
		if key < target.Val {
			target = target.Left
		} else {
			target = target.Right
		}
	}
	if target == nil {
		// 没找到 key
		return root
	}
	if target.Left == nil {
		// 左子树为空，用右孩子节点接任
		// 这个分支可以没有，各个版本需要保持一致，不然接任者不一样，删除后的结果不一致
		if targetParent.Left == target {
			targetParent.Left = target.Right
		} else {
			targetParent.Right = target.Right
		}
	} else if target.Right == nil {
		// 右子树为空，用左孩子节点接任
		if targetParent.Left == target {
			targetParent.Left = target.Left
		} else {
			targetParent.Right = target.Left
		}
	} else {
		// 找中序后继节点接任，找比target大的最小的节点，target的右子树的最左节点
		successor, successorParent := target.Right, target
		for successor.Left != nil {
			successorParent = successor
			successor = successor.Left
		}
		// 接任者 替换
		target.Val = successor.Val
		// 接任者 可能有右子树，接到接任者的父节点上
		if target == successorParent {
			successorParent.Right = successor.Right
		} else {
			successorParent.Left = successor.Right
		}
	}
	return dummy.Left
}
