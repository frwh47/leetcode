# LeetCode 2095 删除链表的中间节点
## 题目
给你一个链表的头节点 head 。删除 链表的 中间节点 ，并返回修改后的链表的头节点 head 。

长度为 n 链表的中间节点是从头数起第 ⌊n / 2⌋ 个节点（下标从 0 开始），其中 ⌊x⌋ 表示小于或等于 x 的最大整数。

对于 n = 1、2、3、4 和 5 的情况，中间节点的下标分别是 0、1、1、2 和 2 。

## 示例
### 示例 1
输入：head = [1,3,4,7,1,2,6]
输出：[1,3,4,1,2,6]
### 示例 2
输入：head = [1,2,3,4]
输出：[1,2,4]
### 示例 3
输入：head = [2,1]
输出：[2]

## 解题思路
用快慢两个指针，快指针每次走两步，慢指针每次走一步
快指针遍历到尾部时，慢指针指向中点，即将删除的节点
## 解法1
```go
package p2095

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) deleteMiddle(head *ListNode) *ListNode {
  if head == nil || head.Next == nil {
    return nil
  }
  prev, slow, fast := head, head, head
  for fast != nil && fast.Next != nil {
    fast = fast.Next.Next
    prev = slow
    slow = slow.Next
  }
  prev.Next = slow.Next
  return head
}
``` 
