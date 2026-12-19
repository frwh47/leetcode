package common

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

// 构建链表
func BuildLinkedList(nums []int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for _, n := range nums {
		node := &ListNode{Val: n}
		tail.Next = node
		tail = node
	}
	return dummy.Next
}

// 打印链表
func PrintLinkedList(head *ListNode) {
	for p := head; p != nil; p = p.Next {
		fmt.Print(p.Val, " -> ")
	}
	fmt.Println()
}

func LinkedListToSlice(head *ListNode) []int {
	values := make([]int, 0, 10)
	for p := head; p != nil; p = p.Next {
		values = append(values, p.Val)
	}
	return values
}
