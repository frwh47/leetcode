# LeetCode 649 Dota2 参议院
## 题目
Dota2 的世界里有两个阵营：Radiant（天辉）和 Dire（夜魇）
Dota2 参议院由来自两派的参议员组成。现在参议院希望对一个 Dota2 游戏里的改变作出决定。他们以一个基于轮为过程的投票进行。在每一轮中，每一位参议员都可以行使两项权利中的 一 项：

剥夺一名参议员的权利：一名参议员可以使另一名参议员在本轮及所有后续轮次中失去所有权利。
宣布胜利：如果参议员发现有权利投票的参议员都是 同一个阵营的 ，他可以宣布胜利并决定在游戏中的有关变化。
给你一个字符串 senate 代表每个参议员的阵营。字母 'R' 和 'D'分别代表了 Radiant（天辉）和 Dire（夜魇）。然后，如果有 n 个参议员，给定字符串的大小将是 n。

以轮为基础的过程从给定顺序的第一个参议员开始到最后一个参议员结束。这一过程将持续到投票结束。所有失去权利的参议员将在过程中被跳过。

假设每一位参议员都足够聪明，会为自己的政党做出最好的策略，你需要预测哪一方最终会宣布胜利并在 Dota2 游戏中决定改变。输出应该是 "Radiant" 或 "Dire" 。
## 示例
### 示例 1
输入：senate = "RD"
输出："Radiant"
### 示例 2
输入：senate = "RDD"
输出："Dire"
## 解题思路
模拟参议员的投票过程，从第一个参议员开始，向右找到第一个另一派的对手，
找到就禁止他，如果找不到本派获胜。
第一个参议员投票后，把他从最左侧移到最右侧，删掉被禁止的议员。
然后下一个议员投票，直到一派获胜

## 解法1
```go
package p0649

type Solution1 struct{}

// 时间复杂度 O(N*N)  删除对手时会移动元素
// 空间复杂度 O(N) senate转为切片
func (s *Solution1) predictPartyVictory(senate string) string {
  if len(senate) < 1 {
    return ""
  }
  queue := []byte(senate)

  for len(queue) > 1 {
    p1 := queue[0]

    // 找第一个对手
    qn := len(queue)
    i := 1
    for ; i < qn; i++ {
      if p1 != queue[i] {
        break
      }
    }
    if i >= qn-1 {
      // 对手在末位 或者没有对手，不需要再循环了，可以获知p1方获胜
      break
    }
    // 去掉对手，把p1移到最后
    queue = append(queue[:i], queue[i+1:]...)
    queue = append(queue[1:], p1)
  }

  if queue[0] == 'R' {
    return "Radiant"
  }
  return "Dire"
}
```
## 解法2
解法1每一轮投票都需要把第一个议员以后最后，删除被禁止的议员，
这会导致大量的数据移动，时间复杂度为O(N*N)

解法2 使用双队列，一列包含R议员，一列包含D议员，
比较根据他们的序号可知序号小的在前面，序号大的在后面，前面的议员会禁止另一派后面的议员，前面的议员放入队尾并+n准备下轮投票
依次投票直到一方没有议员了结束，还有议员的一方获胜
```go
package p0649

type Solution2 struct{}

// 最佳方案
// 时间复杂度 O(N)
// 空间复杂度 O(N) 两个队列
func (s *Solution2) predictPartyVictory(senate string) string {
  n := len(senate)
  if n == 0 {
    return ""
  }
  rQue := make([]int, 0, n)
  dQue := make([]int, 0, n)
  for i := 0; i < n; i++ {
    if senate[i] == 'R' {
      rQue = append(rQue, i)
    } else {
      dQue = append(dQue, i)
    }
  }
  for len(rQue) > 0 && len(dQue) > 0 {
    // 下标小的在前面，获胜，添加到末尾，并且+n以免和本轮混淆，准备下一轮
    if rQue[0] < dQue[0] {
      rQue = append(rQue, rQue[0]+n)
    } else {
      dQue = append(dQue, dQue[0]+n)
    }

    rQue = rQue[1:]
    dQue = dQue[1:]
  }

  if len(rQue) > 0 {
    return "Radiant"
  }
  return "Dire"
}
```

## 解法3
针对解法1的优化，不移动被禁掉的议员，不移动投过票的议员。
用rCount，dCount分别记录两派现存多少个议员，用pendingBanR，pendingBanD记录待禁止的议员
禁用议员直接改为P与RD分开。遍历时遇到R，先看pendingBanR是否大于0，如果大于0说明前面有D已经把这个R禁止了，pendingBanR-1，R改为P；如果pendingBanR等于0，说明前面没有D禁止这个R，dCount-1, pendingBanD+1；这个R遍历结束，如果rCount和dCount都大于0 那么继续遍历，直到一方为0

```go
package p0649

type Solution3 struct{}

// 时间复杂度 O(N*N)
// 空间复杂度 O(N)  senate转为切片
func (s *Solution3) predictPartyVictory(senate string) string {
  n := len(senate)
  if n < 1 {
    return ""
  }
  table := []byte(senate)

  rCount, dCount := 0, 0
  for _, ch := range table {
    if ch == 'R' {
      rCount++
    } else {
      dCount++
    }
  }

  pendingBanR, pendingBanD := 0, 0
  for rCount > 0 && dCount > 0 {
    for i := 0; i < n && rCount > 0 && dCount > 0; i++ {
      if table[i] == 'P' {
        continue
      }
      if table[i] == 'R' {
        if pendingBanR > 0 {
          pendingBanR--
          table[i] = 'P'
        } else {
          pendingBanD++
          dCount--
        }
      } else {
        if pendingBanD > 0 {
          pendingBanD--
          table[i] = 'P'
        } else {
          pendingBanR++
          rCount--
        }
      }
    }
  }

  if rCount > 0 {
    return "Radiant"
  }
  return "Dire"
}
```
## 解法4
```go
package p0649

import "container/list"

type Solution5 struct{}

// 用list双链表 模拟投票
// 时间复杂度 O(N*N)
// 空间复杂度 O(N)
func (so *Solution5) predictPartyVictory(senate string) string {
  queue := list.New()

  n := len(senate)
  rCount, dCount := 0, 0
  for i := 0; i < n; i++ {
    if senate[i] == 'R' {
      rCount++
    } else {
      dCount++
    }
    queue.PushBack(senate[i])
  }

  for rCount > 0 && dCount > 0 {
    cur := queue.Front()
    for p := cur.Next(); p != nil; {
      if p.Value == cur.Value {
        p = p.Next()
      } else {
        if p.Value.(byte) == 'R' {
          rCount--
        } else {
          dCount--
        }
        // 禁止对手，删除
        queue.Remove(p)

        // 把cur从首端移到末端
        // 从首端摘下
        queue.Remove(cur)
        // 加到末端
        queue.PushBack(cur.Value)
        break
      }
    }
  }

  if rCount > 0 {
    return "Radiant"
  }
  if dCount > 0 {
    return "Dire"
  }
  return ""
}
```
