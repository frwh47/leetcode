# LeetCode 2390 从字符串中移除星号
## 题目
给你一个包含若干星号 * 的字符串 s 。
在一步操作中，你可以：
选中 s 中的一个星号。
移除星号 左侧 最近的那个 非星号 字符，并移除该星号自身。
返回移除 所有 星号之后的字符串。

## 示例
### 示例 1
输入：s = "leet**cod*e"
输出："lecoe"

## 解题思路
用栈来模拟操作，从左到右遍历字符串，模拟入栈出栈，最后栈里剩下的就是最终字符串

## 解法1
```go
package p2390

type Solution1 struct{}

// 用slice模拟栈，从左往右遍历字符串，遇到*就出栈，非*就入栈
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution1) removeStars(s string) string {
  n := len(s)
  stack := make([]byte, n)
  // 栈顶下标，永远指向下一次入栈的位置，top=0空栈
  top := 0
  for i := 0; i < n; i++ {
    if s[i] == '*' {
      if top > 0 {
        // 出栈
        top--
      }
    } else {
      // 入栈
      stack[top] = s[i]
      top++
    }
  }
  return string(stack[:top])
}
```
## 解法2
思路和解法1一致，实现略有不同
```go
package p2390

type Solution2 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (so *Solution2) removeStars(s string) string {
  n := len(s)
  // 预分配了空间，但是len=0，需要用append追加数据
  stack := make([]byte, 0, n)
  for i := 0; i < n; i++ {
    if s[i] == '*' {
      sn := len(stack)
      if sn > 0 {
        // 出栈
        stack = stack[:sn-1]
      }
    } else {
      // 入栈
      stack = append(stack, s[i])
    }
  }
  return string(stack)
}
```
