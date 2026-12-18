# LeetCode 392 判断子序列
## 题目
给定字符串 s 和 t ，判断 s 是否为 t 的子序列。

字符串的一个子序列是原始字符串删除一些（也可以不删除）字符而不改变剩余字符相对位置形成的新字符串。（例如，"ace"是"abcde"的一个子序列，而"aec"不是）。

两个字符串都只由小写字符组成。

## 示例
### 示例 1
输入：s = "abc", t = "ahbgdc"
输出：true
### 示例 2
输入：s = "axc", t = "ahbgdc"
输出：false

## 解题思路
用is和it两个下标同时遍历s和t，字母相等两个下标都加1，字母不相等it加1，继续比较，直到有一个字符串遍历结束。如果is达到结尾那么说明是子序列，否则不是

## 解法
```go
// s的长度为M，t的长度为N
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func isSubsequence(s, t string) bool {
  ns, nt := len(s), len(t)
  if ns > nt {
    return false
  }

  is, it := 0, 0
  for is < ns && it < nt {
    if s[is] == t[it] {
      is++
    }
    it++
  }
  return is == ns
}
```
