package p0234

import "fmt"

type Solution2 struct {
}

func (s *Solution2) isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return false
	}

	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	//print(head)
	secondHead := reverse(slow.Next)
	slow.Next = nil
	//print(head)
	//print(secondHead)

	ret := true
	for p1, p2 := head, secondHead; p2 != nil; p1, p2 = p1.Next, p2.Next {
		if p1.Val != p2.Val {
			ret = false
			break
		}
	}

	slow.Next = reverse(secondHead)
	//print(head)
	return ret
}

func reverse(head *ListNode) *ListNode {
	dummy := &ListNode{}
	var next *ListNode
	for p := head; p != nil; p = next {
		next = p.Next
		p.Next = dummy.Next
		dummy.Next = p
	}
	return dummy.Next
}

func print(head *ListNode) {
	for p := head; p != nil; p = p.Next {
		fmt.Print(p.Val, " -> ")
	}
	fmt.Println()
}
