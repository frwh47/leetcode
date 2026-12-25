# LeetCode 206 反转链表
## 题目
给你单链表的头节点 head ，请你反转链表，并返回反转后的链表。
## 示例 
### 示例 1
输入：head = [1,2,3,4,5]
输出：[5,4,3,2,1]
### 示例 2
输入：head = [1,2]
输出：[2,1]
### 示例 3
输入：head = []
输出：[]

## 解题思路
遍历链表的同时，把每个节点依次插入新链表，每次都在新链表的头部插入
## 解法1 
```go
package p0206

type Solution0 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (so *Solution0) reverseList(head *ListNode) *ListNode {
  var newHead *ListNode

  for p := head; p != nil; {
    // 先保存下一个节点，因为接下来要修改p.Next
    next := p.Next
    // 从头部插入，即逆序
    p.Next = newHead
    newHead = p
    // 继续下一个节点
    p = next
  }

  return newHead
}

```
## 解法2
递归的解法，空链表或只有一个节点的链表无需处理
递归翻转第二个节点及以后的部分，翻转后再把头节点追加到新链表尾部
由于是先递归，后处理头结点，所以是从后往前翻转，和解法1相反
即先翻转倒数第二个节点和最后一个节点组成的链表，把倒数第二个节点接到末尾；
然后是倒数第三个接到末尾。。。
```go
package p0206

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution2) reverseList(head *ListNode) *ListNode {
  if head == nil || head.Next == nil {
    // 空链表或者只有一个节点，翻转前和翻转后一致，直接返回
    return head
  }
  newHead := so.reverseList(head.Next)

  // head.Next 原来的第二个节点，现在是最后一个节点，把head接到 head.Next后面
  head.Next.Next = head
  // head 后面没有节点了，置为nil
  head.Next = nil
  return newHead
}

```

