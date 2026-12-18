# LeetCode 345 反转字符串中的元音字母

## 题目
给你一个字符串 s ，仅反转字符串中的所有元音字母，并返回结果字符串。
元音字母包括 'a'、'e'、'i'、'o'、'u'，且可能以大小写两种形式出现不止一次。

## 示例
### 示例 1
输入：s = "IceCreAm"
输出："AceCreIm"

## 解题思路
双指针分别从两端找元音字母，两边都找到后交换，继续找继续交换，直到两个指针相遇

## 解法1
```go
// 双指针分别从两端找元音字母，两边都找到后交换，继续找继续交换，直到两个指针相遇
// str长度为N
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func reverseVowels(str string) string {
  str2 := []byte(str)
  for i, j := 0, len(str2)-1; i < j; {
    if !isVowel(str2[i]) {
      i++
      continue
    }
    if !isVowel(str2[j]) {
      j--
      continue
    }
    str2[i], str2[j] = str2[j], str2[i]
    i++
    j--
  }

  return string(str2)
}

func isVowel(ch byte) bool {
  switch ch {
  case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
    return true
  }
  return false
}
```
