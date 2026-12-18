package common

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func BuildTree(data []int) *TreeNode {
	if len(data) == 0 {
		return nil
	}

	nodes := make([]*TreeNode, len(data))
	for i, n := range data {
		nodes[i] = &TreeNode{Val: n}

		if i > 0 {
			parentId := (i - 1) / 2
			if i%2 == 1 {
				nodes[parentId].Left = nodes[i]
			} else {
				nodes[parentId].Right = nodes[i]
			}
		}
	}

	return nodes[0]
}
