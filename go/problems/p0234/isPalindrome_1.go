package p0234

type Solution1 struct {
}

func (s *Solution1) isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return false
	}

	arr := make([]int, 0)
	for p := head; p != nil; p = p.Next {
		arr = append(arr, p.Val)
	}

	i, j := 0, len(arr)-1
	for i < j {
		if arr[i] != arr[j] {
			return false
		}
		i, j = i+1, j-1
	}
	return true
}
