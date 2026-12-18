# LeetCode 394 字符串解码
## 题目
给定一个经过编码的字符串，返回它解码后的字符串。

编码规则为: k[encoded_string]，表示其中方括号内部的 encoded_string 正好重复 k 次。注意 k 保证为正整数。
你可以认为输入字符串总是有效的；输入字符串中没有额外的空格，且输入的方括号总是符合格式要求的。
此外，你可以认为原始数据不包含数字，所有的数字只表示重复的次数 k ，例如不会出现像 3a 或 2[4] 的输入。
测试用例保证输出的长度不会超过 105。

## 示例
### 示例 1
输入：s = "3[a]2[bc]"
输出："aaabcbc"
### 示例 2
输入：s = "3[a2[c]]"
输出："accaccacc"
### 示例 3
输入：s = "2[abc]3[cd]ef"
输出："abcabccdcdcdef"
### 示例 4
输入：s = "abc3[cd]xyz"
输出："abccdcdcdxyz"

## 解题思路
根据题意，需要把[]中的内容重复k次
遍历字符串，把字母记录和数字分开记录，遇到 [ 时把数字和字符串入栈
可以用两个栈分别存储，也可以用一个栈存结构体包含数字和字符串
继续遍历继续记录[]之间的字母，
遇到 ]时 出栈，[]中的字符在字符串中重复k次，和前面的字符串拼接起来
然后继续循环处理完所有字母
## 解法1
```go
package p0394

import "strings"

type Solution3 struct{}

type frame struct {
  k      int
  preStr string
}

// 输入s的长度为N，输出字符串长度为M，M大于等于N
// 时间复杂度 O(M)
// 空间复杂度 O(M)
func (so *Solution3) decodeString(s string) string {
  n := len(s)
  stack := make([]frame, n)
  segment := ""
  k := 0
  for i := 0; i < n; i++ {
    ch := s[i]
    switch {
    case '0' <= ch && ch <= '9':
      k = k*10 + int(ch-'0')
    case ch == '[':
      stack = append(stack, frame{k: k, preStr: segment})
      k = 0
      segment = ""
    case ch == ']':
      f := stack[len(stack)-1]
      stack = stack[:len(stack)-1]
      segment = f.preStr + strings.Repeat(segment, f.k)
    default:
      segment += string(ch)
    }
  }
  return segment
}
``` 
