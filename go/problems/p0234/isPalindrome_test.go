package p0234

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_isPalindrome_1(t *testing.T) {
	head := build([]int{1, 2, 3, 3, 2, 1})
	test_isPalindrome(head, true, t)

	head = build([]int{1, 2, 3, 4, 3, 2, 1})
	test_isPalindrome(head, true, t)
}

func Test_isPalindrome_false(t *testing.T) {
	head := build([]int{})
	test_isPalindrome(head, false, t)

	head = build([]int{1, 2})
	test_isPalindrome(head, false, t)

	head = build([]int{1, 2, 3})
	test_isPalindrome(head, false, t)

	head = build([]int{1, 2, 3, 4, 2, 1})
	test_isPalindrome(head, false, t)
}

func test_isPalindrome(head *ListNode, expected bool, t *testing.T) {
	for _, solution := range solutions() {
		actual := solution.isPalindrome(head)
		assert.Equal(t, expected, actual)
	}
}

func solutions() []IsPalindrome {
	return []IsPalindrome{&Solution1{}, &Solution2{}, &Solution3{}}
}

func build(nodes []int) *ListNode {
	dummy := ListNode{}
	var head, tail *ListNode = &dummy, &dummy

	for _, val := range nodes {
		node := ListNode{}
		node.Val = val

		tail.Next = &node
		tail = &node
	}
	return head.Next
}
