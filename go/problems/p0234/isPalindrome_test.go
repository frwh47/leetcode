package p0234

import (
	"testing"

	"leetcode/golang/problems/common"

	"github.com/stretchr/testify/assert"
)

func Test_isPalindrome_1(t *testing.T) {
	head := common.BuildLinkedList([]int{1, 2, 3, 3, 2, 1})
	test_isPalindrome(head, true, t)

	head = common.BuildLinkedList([]int{1, 2, 3, 4, 3, 2, 1})
	test_isPalindrome(head, true, t)
}

func Test_isPalindrome_false(t *testing.T) {
	head := common.BuildLinkedList([]int{})
	test_isPalindrome(head, false, t)

	head = common.BuildLinkedList([]int{1, 2})
	test_isPalindrome(head, false, t)

	head = common.BuildLinkedList([]int{1, 2, 3})
	test_isPalindrome(head, false, t)

	head = common.BuildLinkedList([]int{1, 2, 3, 4, 2, 1})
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
