package common

import (
	"fmt"
	"strings"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func BuildTree(data []any) *TreeNode {
	if len(data) == 0 || data[0] == nil {
		return nil
	}
	var root *TreeNode = &TreeNode{Val: data[0].(int)}
	queue := []*TreeNode{root}
	for i, size := 1, len(data); i < size; i++ {
		var node *TreeNode
		if data[i] == nil {
			node = nil
		} else {
			node = &TreeNode{Val: data[i].(int)}
			queue = append(queue, node)
		}

		if i%2 == 1 {
			queue[0].Left = node
		} else {
			queue[0].Right = node
			queue = queue[1:]
		}
	}

	return root
}

func PrintTree(root *TreeNode) {
	if root == nil {
		return
	}
	fmt.Println("{ { { Tree = = =")
	queue := []*TreeNode{root}

	var sb strings.Builder
	sb.Grow(1024)
	for len(queue) > 0 {
		sb.Reset()
		qn := len(queue)
		for i := 0; i < qn; i++ {
			node := queue[0]
			queue = queue[1:]

			sb.WriteString(TreeNodeString(node))

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		fmt.Println(sb.String())
	}

	fmt.Println("= = = Tree } } }")
}

// TreeNodeString 节点字符串表示 parent (Left, Right)
// 例如：1 (2, 3)
// 例如：2 (N, 5)
// 例如：3 (N, N)
func TreeNodeString(node *TreeNode) string {
	if node == nil {
		return ""
	}
	var sb strings.Builder
	sb.Grow(16)

	sb.WriteString(fmt.Sprintf("%d", node.Val))
	sb.WriteString(" (")
	if node.Left == nil {
		sb.WriteString("N")
	} else {
		sb.WriteString(fmt.Sprintf("%d", node.Left.Val))
	}
	sb.WriteString(", ")
	if node.Right == nil {
		sb.WriteString("N")
	} else {
		sb.WriteString(fmt.Sprintf("%d", node.Right.Val))
	}
	sb.WriteString(") ")

	return sb.String()
}

func TreeToSlice(root *TreeNode) []any {
	if root == nil {
		return []any{}
	}
	arr := make([]any, 0, 64)
	queue := make([]*TreeNode, 0, 64)
	queue = append(queue, root)
	for len(queue) > 0 {
		qn := len(queue)
		for i := 0; i < qn; i++ {
			node := queue[i]
			if node == nil {
				arr = append(arr, nil)
			} else {
				arr = append(arr, node.Val)
				queue = append(queue, node.Left)
				queue = append(queue, node.Right)
			}
		}
		queue = queue[qn:]
	}

	end := len(arr) - 1
	for end >= 0 && arr[end] == nil {
		end--
	}
	return arr[:end+1]
}
