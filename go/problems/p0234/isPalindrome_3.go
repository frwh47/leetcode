package p0234

type Solution3 struct {
}

func (s *Solution3) isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return false
	}

	length := length(head)
	stack := make([]int, length/2)
	top := 0
	p := head
	for top < length/2 {
		stack[top] = p.Val
		top++
		p = p.Next
	}
	if length%2 != 0 {
		p = p.Next
	}
	for p != nil {
		if stack[top-1] != p.Val {
			return false
		}
		top, p = top-1, p.Next
	}
	return true
}

func length(head *ListNode) int {
	count := 0
	for p := head; p != nil; p = p.Next {
		count++
	}
	return count
}
