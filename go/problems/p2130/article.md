# LeetCode 2130 链表最大孪生和
## 题目
在一个大小为 n 且 n 为 偶数 的链表中，对于 0 <= i <= (n / 2) - 1 的 i ，第 i 个节点（下标从 0 开始）的孪生节点为第 (n-1-i) 个节点 。

比方说，n = 4 那么节点 0 是节点 3 的孪生节点，节点 1 是节点 2 的孪生节点。这是长度为 n = 4 的链表中所有的孪生节点。
孪生和 定义为一个节点和它孪生节点两者值之和。

给你一个长度为偶数的链表的头节点 head ，请你返回链表的 最大孪生和 。
## 示例
### 示例 1
输入：head = [4,2,2,3]
输出：7
解释：
链表中的孪生节点为：
- 节点 0 是节点 3 的孪生节点，孪生和为 4 + 3 = 7 。
- 节点 1 是节点 2 的孪生节点，孪生和为 2 + 2 = 4 。
所以，最大孪生和为 max(7, 4) = 7 。
## 解题思路
以长度为6的链表0-1->2->3->4->5为例，0和5，1和4,2和3是孪生节点
想象从链表中间断开形成 0->1->2 和 3->4->5
再把 0->1->2 反转成 2->1->0 这样就可以遍历两个链表算出孪生和，并计算最大值
## 解法1
```go
用快慢指针找到中点，反转前半段，计算孪生和
这里没有直接反转前半段，而是复制新的节点生成新的逆序前半段，不修改输入的链表
package p2130

import "math"

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution1) pairSum(head *ListNode) int {
  dummy1 := &ListNode{}
  fast, slow := head, head
  // 题目保证链表是偶数个节点
  // 用快慢指针，循环结束时slow指向后半段的起点
  for fast != nil && fast.Next != nil {
    fast = fast.Next.Next

    // 复制并逆序前半段节点
    node := &ListNode{Val: slow.Val, Next: dummy1.Next}
    dummy1.Next = node
    slow = slow.Next
  }

  maxSum := math.MinInt
  for p1, p2 := dummy1.Next, slow; p1 != nil && p2 != nil; p1, p2 = p1.Next, p2.Next {
    maxSum = max(p1.Val+p2.Val, maxSum)
  }
  return maxSum
}
```
## 解法2
```go
解法2和解法1思路一致
实现略有不同，解法2直接修改输入链表，反转前半段，求孪生和后，再次反转前半段恢复输入链表
package p2130

import "math"

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (so *Solution2) pairSum(head *ListNode) int {
  dummy1 := &ListNode{}
  fast, slow := head, head
  // 题目保证链表是偶数个节点
  // 用快慢指针，循环结束时slow指向后半段的起点
  for fast != nil && fast.Next != nil {
    fast = fast.Next.Next

    // 逆序前半段节点
    next := slow.Next
    slow.Next = dummy1.Next
    dummy1.Next = slow
    slow = next
  }

  maxSum := math.MinInt
  for p1, p2 := dummy1.Next, slow; p1 != nil && p2 != nil; p1, p2 = p1.Next, p2.Next {
    maxSum = max(p1.Val+p2.Val, maxSum)
  }

  // 恢复链表
  // 逆序前半段，tail1逆序后的尾节点
  p, tail1 := dummy1.Next, dummy1.Next
  dummy1.Next = nil
  for p != nil {
    next := p.Next

    p.Next = dummy1.Next
    dummy1.Next = p
    p = next
  }
  // 前半段 + 后半段
  if tail1 != nil {
    tail1.Next = slow
  }
  return maxSum
}
```

