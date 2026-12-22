# LeetCode 328 奇偶链表
## 题目
给定单链表的头节点 head ，将所有索引为奇数的节点和索引为偶数的节点分别分组，保持它们原有的相对顺序，然后把偶数索引节点分组连接到奇数索引节点分组之后，返回重新排序的链表。

第一个节点的索引被认为是 奇数 ， 第二个节点的索引为 偶数 ，以此类推。

请注意，偶数组和奇数组内部的相对顺序应该与输入时保持一致。
你必须在 O(1) 的额外空间复杂度和 O(n) 的时间复杂度下解决这个问题。
## 示例
### 示例 1
输入: head = [1,2,3,4,5]
输出: [1,3,5,2,4]
### 示例 2
输入: head = [2,1,3,5,6,4,7]
输出: [2,3,6,7,1,5,4]
## 解题思路
先定义两个哨兵分别做奇偶链表的头结点，遍历链表，依次把节点追加到奇链表或偶链表
最后把两个链表连起来

## 解法1
```go
package p0328

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) oddEvenList(head *ListNode) *ListNode {
  oddDummy := &ListNode{}
  evenDummy := &ListNode{}
  oddTail, evenTail := oddDummy, evenDummy

  for p := head; p != nil; {
    oddTail.Next = p
    oddTail = p
    p = p.Next

    if p != nil {
      evenTail.Next = p
      evenTail = p
      p = p.Next
    }
  }
  // 如果链表长度为奇数，此时evenTail.Next还指向原链表中后续奇数节点，断开
  // 如果链表长度为偶数，此时evenTail.Next就是nil，再赋值为nil是幂等的空操作
  evenTail.Next = nil
  // 偶数节点链表接到奇数节点链表尾部
  oddTail.Next = evenDummy.Next
  return oddDummy.Next
}
```
