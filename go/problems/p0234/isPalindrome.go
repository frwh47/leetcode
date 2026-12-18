package p0234

type ListNode struct {
	Val  int
	Next *ListNode
}

type IsPalindrome interface {
	isPalindrome(head *ListNode) bool
}
